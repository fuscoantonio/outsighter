package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"vita/internal/analysis"
	"vita/internal/collector"
	"vita/internal/geocode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store is persistence only: SQL in, rows out. Deciding whether a location
// needs a live geocode call - and holding the geocoder that would make it -
// belongs to Resolver, one level up, not here. See CachedGeocode/CacheGeocode.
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

// SaveResult reports what an extraction produced, so a caller can log the
// difference between real work and a redelivery that changed nothing.
type SaveResult struct {
	Mentions int
	Events   int
	Skipped  int
}

// Save persists one extraction. points holds one already-resolved coordinate
// per event, aligned by index - resolving them is Resolver's job, done before
// this is ever called, so nothing in here waits on anything but Postgres.
// Shorter than extraction.Events, or nil, is treated as "nothing resolved for
// any of them" rather than a panic: the two are independently constructed by
// the caller, and a mismatch should degrade to ungeocoded, not crash.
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

		saved, err := s.saveMention(ctx, tx, doc, index, inferred, point)
		if err != nil {
			return result, err
		}
		switch {
		case saved:
			result.Mentions++
			result.Events++
		default:
			result.Skipped++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("committing extraction for %s: %w", doc.ExternalID, err)
	}
	return result, nil
}

// saveMention writes one mention and the event it belongs to, reporting whether
// it was new.
//
// The mention's unique key is what makes redelivery safe: the broker is
// at-least-once, so the same extraction can arrive twice, and the second one
// must not produce a second pin on the map. index is part of that key because a
// single document routinely describes several happenings, and they would
// otherwise collide with each other rather than with a redelivery.
func (s *Store) saveMention(ctx context.Context, tx pgx.Tx, doc collector.Document, index int, inferred analysis.InferredEvent, point *geocode.Point) (bool, error) {
	raw, err := json.Marshal(inferred)
	if err != nil {
		return false, fmt.Errorf("encoding inferred event: %w", err)
	}

	publishedDate, err := parseTime(doc.ReferenceDate)
	if err != nil {
		return false, fmt.Errorf("%s: %w", doc.ExternalID, err)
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
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inserting mention for %s: %w", doc.ExternalID, err)
	}

	eventID, err := s.resolveEvent(ctx, tx, inferred, point)
	if err != nil {
		return false, err
	}

	_, err = tx.Exec(ctx,
		`UPDATE event_mention SET event_id = $1 WHERE id = $2`,
		eventID, mentionID)
	if err != nil {
		return false, fmt.Errorf("attaching mention %s to event %s: %w", mentionID, eventID, err)
	}

	_, err = tx.Exec(ctx,
		`UPDATE event SET mention_count = mention_count + 1, updated_at = now() WHERE id = $1`,
		eventID)
	if err != nil {
		return false, fmt.Errorf("counting mention on event %s: %w", eventID, err)
	}

	return true, nil
}

// resolveEvent decides which event a mention belongs to.
//
// This is the seam the resolution design plugs into: today it always creates a
// new event, which is the "no candidate cleared the threshold" outcome. Adding
// blocking on (date_bucket, geo_cell) and scoring inside the block means
// returning an existing id here instead, and nothing above needs to change.
//
// It still cannot merge on more than title similarity today, which is why
// this remains create-only: geocoding gives it coordinates, but blocking and
// scoring on them is the next piece, not this one.
//
// point arrives already resolved - by Save, before the transaction this runs
// in was opened - rather than being looked up here, so this stays fast,
// local Postgres work with nothing in it that waits on the network.
func (s *Store) resolveEvent(ctx context.Context, tx pgx.Tx, inferred analysis.InferredEvent, point *geocode.Point) (string, error) {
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

	var longitude, latitude *float64
	if point != nil {
		longitude, latitude = &point.Longitude, &point.Latitude
	}

	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO event (
			title, start_time, end_time, start_time_precision, duration_type,
			location_text, geom, categories, tags, organizer, mood, is_family_friendly
		)
		VALUES ($1, $2, $3, $4, $5, $6, ST_SetSRID(ST_MakePoint($7, $8), 4326)::geography, $9, $10, $11, $12, $13)
		RETURNING id`,
		title, startTime, endTime, nullable(inferred.StartTimePrecision), nullable(inferred.DurationType),
		nullable(inferred.Location), longitude, latitude, categories, tags, nullable(inferred.Organizer),
		nullable(inferred.Mood), inferred.IsFamilyFriendly,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("creating event %q: %w", title, err)
	}
	return id, nil
}

// UngeocodedEvents counts events with no coordinates: a health metric that
// should stay near zero if live geocoding is keeping up, and the backlog a
// future retry pass would work through for the ones that failed rather than
// simply had no location text.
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

// parseTime accepts the RFC3339-with-offset the pipeline standardizes on, and
// treats an empty value as unknown rather than as the zero time.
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

// nullable keeps empty strings out of columns where "unset" and "empty" should
// not look the same to a query.
func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
