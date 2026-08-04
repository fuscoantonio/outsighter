package store

import (
	"context"
	"encoding/json"
	"fmt"

	"outsighter/internal/analysis"
	"outsighter/internal/geocode"

	"github.com/jackc/pgx/v5"
)

func (s *Store) Reresolve(ctx context.Context, timezone string) (SaveResult, error) {
	var result SaveResult

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("beginning rebuild: %w", err)
	}
	defer tx.Rollback(ctx)

	points, err := knownPoints(ctx, tx)
	if err != nil {
		return result, err
	}

	if _, err := tx.Exec(ctx, `UPDATE event_mention SET event_id = NULL`); err != nil {
		return result, fmt.Errorf("detaching mentions: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM event`); err != nil {
		return result, fmt.Errorf("clearing events: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT id, raw FROM event_mention
		ORDER BY published_date NULLS FIRST, id`)
	if err != nil {
		return result, fmt.Errorf("reading mentions: %w", err)
	}

	type mention struct {
		id       string
		inferred analysis.InferredEvent
	}
	var mentions []mention

	for rows.Next() {
		var id string
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return result, fmt.Errorf("reading mention: %w", err)
		}
		var inferred analysis.InferredEvent
		if err := json.Unmarshal(raw, &inferred); err != nil {
			rows.Close()
			return result, fmt.Errorf("decoding mention %s: %w", id, err)
		}
		mentions = append(mentions, mention{id, inferred})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("reading mentions: %w", err)
	}

	for _, m := range mentions {
		created, err := s.resolveEvent(ctx, tx, m.id, m.inferred, points[m.inferred.Location], timezone)
		if err != nil {
			return result, err
		}
		result.Mentions++
		if created {
			result.Events++
		} else {
			result.Merged++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("committing rebuild: %w", err)
	}
	return result, nil
}

func knownPoints(ctx context.Context, tx pgx.Tx) (map[string]*geocode.Point, error) {
	rows, err := tx.Query(ctx, `
		SELECT location_text, ST_X(geom::geometry), ST_Y(geom::geometry)
		FROM event WHERE geom IS NOT NULL AND location_text IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("reading known positions: %w", err)
	}
	defer rows.Close()

	points := make(map[string]*geocode.Point)
	for rows.Next() {
		var location string
		var longitude, latitude float64
		if err := rows.Scan(&location, &longitude, &latitude); err != nil {
			return nil, fmt.Errorf("reading known position: %w", err)
		}
		points[location] = &geocode.Point{Longitude: longitude, Latitude: latitude}
	}
	return points, rows.Err()
}
