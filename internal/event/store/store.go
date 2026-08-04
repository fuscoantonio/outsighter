package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"outsighter/internal/analysis"
	"outsighter/internal/collector"
	"outsighter/internal/geocode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("opening event store: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connecting to event store: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

type SaveResult struct {
	Mentions int
	Events   int
	Merged   int
	Skipped  int
}

func (s *Store) Save(ctx context.Context, extraction analysis.EventExtraction, points []*geocode.Point) (SaveResult, error) {
	var result SaveResult

	doc := extraction.Document

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	for index, inferred := range extraction.Events {
		var point *geocode.Point
		if index < len(points) {
			point = points[index]
		}

		saved, created, err := s.saveMention(ctx, tx, doc, index, inferred, point)
		switch {
		case err != nil:
			return result, err
		case saved && created:
			result.Mentions++
			result.Events++
		case saved:
			result.Mentions++
			result.Merged++
		default:
			result.Skipped++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("committing extraction for %s: %w", doc.ExternalID, err)
	}
	return result, nil
}

func (s *Store) saveMention(ctx context.Context, tx pgx.Tx, doc collector.Document, index int, inferred analysis.InferredEvent, point *geocode.Point) (saved, created bool, err error) {
	raw, err := json.Marshal(inferred)
	if err != nil {
		return false, false, fmt.Errorf("encoding inferred event: %w", err)
	}

	publishedDate, err := parseTime(doc.ReferenceDate)
	if err != nil {
		return false, false, fmt.Errorf("%s: %w", doc.ExternalID, err)
	}

	var mentionID string
	err = tx.QueryRow(ctx, `
		INSERT INTO event_mention (
			collector, external_id, content_hash, event_index,
			source_name, source_url, published_date, raw
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (collector, external_id, content_hash, event_index) DO NOTHING
		RETURNING id`,
		doc.Collector, doc.ExternalID, doc.ContentHash, index,
		doc.Source, doc.SourceURL, publishedDate, raw,
	).Scan(&mentionID)

	if err == pgx.ErrNoRows {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("inserting mention for %s: %w", doc.ExternalID, err)
	}

	created, err = s.resolveEvent(ctx, tx, mentionID, inferred, point, doc.Scope.Timezone)
	if err != nil {
		return false, false, err
	}

	return true, created, nil
}

func (s *Store) matchExisting(ctx context.Context, tx pgx.Tx, title, precision, timezone string, startTime *time.Time, point *geocode.Point) (string, error) {
	if startTime == nil {
		return "", nil
	}
	if timezone == "" {
		timezone = "UTC"
	}

	var longitude, latitude *float64
	if point != nil {
		longitude, latitude = &point.Longitude, &point.Latitude
	}

	// Two tellings of one event agree on the instant only when both actually
	// stated a time. Where either says otherwise, the clock component was
	// invented downstream — one page gave a date and it became 07:00, another
	// gave 09:00 — so comparing instants would reject a match on a difference
	// nobody published. Falling back to the day is what that admission is for.
	//
	// The day has to be the local one. A date with no time becomes local
	// midnight, which in summer is 22:00 UTC the day before: comparing UTC days
	// would put a fabricated midnight on the wrong side of the boundary and
	// miss exactly the match this branch exists to make.
	//
	// The window is a range rather than a date_trunc on the column so it still
	// reads the index on start_time.
	rows, err := tx.Query(ctx, `
		SELECT id, title
		FROM event
		WHERE (
		    CASE WHEN $5 = 'exact' AND coalesce(start_time_precision, '') = 'exact'
		      THEN start_time = $1
		      ELSE start_time >= (date_trunc('day', $1::timestamptz AT TIME ZONE $6) AT TIME ZONE $6)
		       AND start_time <  (date_trunc('day', $1::timestamptz AT TIME ZONE $6) AT TIME ZONE $6) + interval '1 day'
		    END
		  )
		  AND (
		    $2::double precision IS NULL OR geom IS NULL
		    OR ST_DWithin(geom, ST_SetSRID(ST_MakePoint($2, $3), 4326)::geography, $4)
		  )`,
		startTime, longitude, latitude, separateVenuesMetres, precision, timezone)
	if err != nil {
		return "", fmt.Errorf("looking for an existing event titled %q: %w", title, err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, candidate string
		if err := rows.Scan(&id, &candidate); err != nil {
			return "", fmt.Errorf("reading event candidate: %w", err)
		}
		if titlesDescribeSameEvent(title, candidate) {
			return id, nil
		}
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("reading event candidates: %w", err)
	}
	return "", nil
}

func (s *Store) resolveEvent(ctx context.Context, tx pgx.Tx, mentionID string, inferred analysis.InferredEvent, point *geocode.Point, timezone string) (bool, error) {
	startTime, err := parseTime(inferred.StartTime)
	if err != nil {
		// A model that returned an unparseable time should not lose the event;
		// the mention keeps the raw value either way.
		startTime = nil
	}
	endTime, err := parseTime(inferred.EndTime)
	if err != nil {
		endTime = nil
	}

	title := inferred.Title
	if title == "" {
		title = "(untitled)"
	}

	categories := inferred.Categories
	if categories == nil {
		categories = []string{}
	}
	tags := inferred.Tags
	if tags == nil {
		tags = []string{}
	}

	existingID, err := s.matchExisting(ctx, tx, title, inferred.StartTimePrecision, timezone, startTime, point)
	if err != nil {
		return false, err
	}
	if existingID != "" {
		if _, err := tx.Exec(ctx,
			`UPDATE event SET mention_count = mention_count + 1, updated_at = now() WHERE id = $1`,
			existingID,
		); err != nil {
			return false, fmt.Errorf("counting a mention against event %q: %w", title, err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE event_mention SET event_id = $1 WHERE id = $2`, existingID, mentionID,
		); err != nil {
			return false, fmt.Errorf("attaching mention to event %q: %w", title, err)
		}
		return false, nil
	}

	var longitude, latitude *float64
	if point != nil {
		longitude, latitude = &point.Longitude, &point.Latitude
	}

	_, err = tx.Exec(ctx, `
		WITH created AS (
			INSERT INTO event (
				title, subtitle, start_time, end_time, start_time_precision, duration_type,
				location_text, geom, categories, tags, organizer, mood,
				is_family_friendly, mention_count
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7,
			        ST_SetSRID(ST_MakePoint($8, $9), 4326)::geography,
			        $10, $11, $12, $13, $14, 1)
			RETURNING id
		)
		UPDATE event_mention
		SET event_id = (SELECT id FROM created)
		WHERE id = $15`,
		title, nullable(inferred.Subtitle), startTime, endTime,
		nullable(inferred.StartTimePrecision), nullable(inferred.DurationType),
		nullable(inferred.Location), longitude, latitude, categories, tags,
		nullable(inferred.Organizer), nullable(inferred.Mood), inferred.IsFamilyFriendly,
		mentionID,
	)
	if err != nil {
		return false, fmt.Errorf("creating event %q: %w", title, err)
	}
	return true, nil
}

func (s *Store) UngeocodedEvents(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM event WHERE geom IS NULL`,
	).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("counting ungeocoded events: %w", err)
	}
	return n, nil
}

func parseTime(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, fmt.Errorf("time %q is not RFC3339: %w", s, err)
	}
	return &t, nil
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
