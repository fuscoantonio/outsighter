package store

import (
	"context"
	"fmt"
	"time"

	"vita/internal/collector"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("opening collection store: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connecting to collection store: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) LastRuns(ctx context.Context) (map[string]time.Time, error) {
	rows, err := s.pool.Query(ctx, `SELECT source_name, last_run_at FROM source_run`)
	if err != nil {
		return nil, fmt.Errorf("reading last run times: %w", err)
	}
	defer rows.Close()

	lastRuns := make(map[string]time.Time)
	for rows.Next() {
		var (
			sourceName string
			lastRunAt  *time.Time
		)
		if err := rows.Scan(&sourceName, &lastRunAt); err != nil {
			return nil, fmt.Errorf("reading last run times: %w", err)
		}
		if lastRunAt != nil {
			lastRuns[sourceName] = *lastRunAt
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading last run times: %w", err)
	}
	return lastRuns, nil
}

// RecordRun moves the last-run cutoff forward and records the outcome.
//
// The cutoff only advances on success: a run that failed halfway may have
// missed documents, and re-collecting a window is cheap next to losing it.
func (s *Store) RecordRun(ctx context.Context, sourceName, collectorName string, at time.Time, documents int, runErr error) error {
	var (
		lastError *string
		lastRunAt *time.Time
	)
	if runErr != nil {
		message := runErr.Error()
		lastError = &message
	} else {
		lastRunAt = &at
	}

	_, err := s.pool.Exec(ctx, `
		INSERT INTO source_run (source_name, collector, last_run_at, last_error, documents, updated_at)
		VALUES ($1, $2, $3, $4, $5, now())
		ON CONFLICT (source_name) DO UPDATE SET
			collector   = EXCLUDED.collector,
			last_run_at = COALESCE(EXCLUDED.last_run_at, source_run.last_run_at),
			last_error  = EXCLUDED.last_error,
			documents   = EXCLUDED.documents,
			updated_at  = now()`,
		sourceName, collectorName, lastRunAt, lastError, documents)
	if err != nil {
		return fmt.Errorf("recording run for %q: %w", sourceName, err)
	}
	return nil
}

type SaveResult struct {
	New     bool
	Changed bool
	Pending bool
}

func (r SaveResult) NeedsAnalysis() bool { return r.Pending }

// Save records a collected document, returning whether it is new or edited.
//
// The key is (collector, external_id) because external_id is opaque: each
// collector produces whatever it can reproduce tomorrow. content_hash covers
// only the source fields that feed the text, so an edit upstream resets
// analyzed_at and the document flows through the pipeline again, while our own
// rendering changes do not.
func (s *Store) Save(ctx context.Context, doc collector.Document) (SaveResult, error) {
	referenceDate, err := parseReferenceDate(doc.ReferenceDate)
	if err != nil {
		return SaveResult{}, fmt.Errorf("%s: %w", doc.ExternalID, err)
	}

	var result SaveResult

	err = s.pool.QueryRow(ctx, `
		WITH prior AS (
			SELECT content_hash
			FROM document
			WHERE collector = $1 AND external_id = $2
		),
		saved AS (
			INSERT INTO document (
				collector, external_id, content_hash, kind,
				source_name, source_url, reference_date
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (collector, external_id) DO UPDATE SET
				content_hash   = EXCLUDED.content_hash,
				kind           = EXCLUDED.kind,
				source_name    = EXCLUDED.source_name,
				source_url     = EXCLUDED.source_url,
				reference_date = EXCLUDED.reference_date,
				last_seen_at   = now(),
				analyzed_at    = CASE
					WHEN document.content_hash IS DISTINCT FROM EXCLUDED.content_hash
					THEN NULL
					ELSE document.analyzed_at
				END
			RETURNING xmax = 0 AS inserted, analyzed_at IS NULL AS pending
		)
		SELECT
			saved.inserted,
			NOT saved.inserted AND (SELECT content_hash FROM prior) IS DISTINCT FROM $3,
			saved.pending
		FROM saved`,
		doc.Collector, doc.ExternalID, doc.ContentHash, doc.Kind,
		doc.Source, doc.SourceURL, referenceDate,
	).Scan(&result.New, &result.Changed, &result.Pending)
	if err != nil {
		return SaveResult{}, fmt.Errorf("saving %s/%s: %w", doc.Collector, doc.ExternalID, err)
	}

	return result, nil
}

// MarkAnalyzed records that analysis is done with a document.
//
// Scoped to the content hash so a late ack for text that has since been edited
// cannot mark the new version analyzed.
func (s *Store) MarkAnalyzed(ctx context.Context, collectorName, externalID, contentHash string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE document
		SET analyzed_at = now()
		WHERE collector = $1 AND external_id = $2 AND content_hash = $3`,
		collectorName, externalID, contentHash)
	if err != nil {
		return fmt.Errorf("marking %s/%s analyzed: %w", collectorName, externalID, err)
	}
	return nil
}

// PendingAnalysis counts documents analysis has not acked, which is the
// number that would be replayed if the pipeline were restarted.
func (s *Store) PendingAnalysis(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM document WHERE analyzed_at IS NULL`,
	).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("counting pending documents: %w", err)
	}
	return n, nil
}

// parseReferenceDate accepts what collectors emit - RFC3339 with an offset -
// and treats an empty value as unknown rather than as the zero time.
func parseReferenceDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, fmt.Errorf("reference date %q is not RFC3339: %w", s, err)
	}
	return &t, nil
}
