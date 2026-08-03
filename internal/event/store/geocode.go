package store

import (
	"context"
	"errors"
	"fmt"

	"outsighter/internal/geocode"

	"github.com/jackc/pgx/v5"
)

func (s *Store) CachedGeocode(ctx context.Context, query string) (*geocode.Point, error) {
	var longitude, latitude float64
	err := s.pool.QueryRow(ctx, `
		SELECT ST_X(geom::geometry), ST_Y(geom::geometry)
		FROM geocode_cache WHERE query = $1`, query,
	).Scan(&longitude, &latitude)
	switch {
	case err == nil:
		return &geocode.Point{Longitude: longitude, Latitude: latitude}, nil
	case errors.Is(err, pgx.ErrNoRows):
		return nil, nil
	default:
		return nil, fmt.Errorf("reading geocode cache for %q: %w", query, err)
	}
}

func (s *Store) CacheGeocode(ctx context.Context, query string, result geocode.Result) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO geocode_cache (query, geom, resolved_name, provider)
		VALUES ($1, ST_SetSRID(ST_MakePoint($2, $3), 4326)::geography, $4, $5)
		ON CONFLICT (query) DO NOTHING`,
		query, result.Point.Longitude, result.Point.Latitude, result.ResolvedName, result.Provider)
	if err != nil {
		return fmt.Errorf("caching geocode result for %q: %w", query, err)
	}
	return nil
}
