package store

import (
	"context"
	"fmt"
	"time"

	"outsighter/internal/collector"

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
	New        bool
	Changed    bool
	Dispatched bool
}

func (r SaveResult) NeedsDispatch() bool { return !r.Dispatched }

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
				dispatched_at  = CASE
					WHEN document.content_hash IS DISTINCT FROM EXCLUDED.content_hash
					THEN NULL
					ELSE document.dispatched_at
				END
			RETURNING xmax = 0 AS inserted, dispatched_at IS NOT NULL AS dispatched
		)
		SELECT
			saved.inserted,
			NOT saved.inserted AND (SELECT content_hash FROM prior) IS DISTINCT FROM $3,
			saved.dispatched
		FROM saved`,
		doc.Collector, doc.ExternalID, doc.ContentHash, doc.Kind,
		doc.Source, doc.SourceURL, referenceDate,
	).Scan(&result.New, &result.Changed, &result.Dispatched)
	if err != nil {
		return SaveResult{}, fmt.Errorf("saving %s/%s: %w", doc.Collector, doc.ExternalID, err)
	}

	return result, nil
}

func (s *Store) MarkDispatched(ctx context.Context, collectorName, externalID, contentHash string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE document
		SET dispatched_at = now()
		WHERE collector = $1 AND external_id = $2 AND content_hash = $3`,
		collectorName, externalID, contentHash)
	if err != nil {
		return fmt.Errorf("marking %s/%s dispatched: %w", collectorName, externalID, err)
	}
	return nil
}

func (s *Store) Undispatched(ctx context.Context) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM document WHERE dispatched_at IS NULL`,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting undispatched documents: %w", err)
	}
	return count, nil
}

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
