package event

import (
	"context"
	"errors"
	"log"
	"strings"

	"outsighter/internal/analysis"
	"outsighter/internal/collector"
	"outsighter/internal/event/store"
	"outsighter/internal/geocode"

	"golang.org/x/sync/singleflight"
)

type Resolver struct {
	store    *store.Store
	geocoder geocode.Geocoder
	points   geocode.PointCache
	inFlight singleflight.Group
}

func NewResolver(eventStore *store.Store, geocoder geocode.Geocoder, points geocode.PointCache) *Resolver {
	return &Resolver{store: eventStore, geocoder: geocoder, points: points}
}

func (r *Resolver) Save(ctx context.Context, extraction analysis.EventExtraction) (store.SaveResult, error) {
	points := make([]*geocode.Point, len(extraction.Events))
	for index, inferred := range extraction.Events {
		points[index] = r.resolveLocation(ctx, inferred.Location, extraction.Document.Scope)
	}
	return r.store.Save(ctx, extraction, points)
}

func (r *Resolver) resolveLocation(ctx context.Context, location string, scope collector.Scope) *geocode.Point {
	location = strings.TrimSpace(location)
	if location == "" || r.geocoder == nil {
		return nil
	}

	query := location
	if scope.Label != "" {
		query = location + ", " + scope.Label
	}
	cacheKey := strings.ToLower(query)

	if r.points != nil {
		if point, found := r.points.Get(cacheKey); found {
			return &point
		}
	}

	// Keyed on the cache key so concurrent workers asking for the same venue
	// share one lookup instead of racing to the geocoder.
	resolved, err, _ := r.inFlight.Do(cacheKey, func() (any, error) {
		return r.lookup(ctx, location, cacheKey, scope)
	})
	if err != nil {
		log.Printf("resolving %q: %v", cacheKey, err)
		return nil
	}

	point, _ := resolved.(*geocode.Point)
	return point
}

func (r *Resolver) lookup(ctx context.Context, location, cacheKey string, scope collector.Scope) (*geocode.Point, error) {
	cached, err := r.store.CachedGeocode(ctx, cacheKey)
	if err != nil {
		return nil, err
	}
	if cached != nil {
		if r.points != nil {
			r.points.Put(cacheKey, *cached)
		}
		return cached, nil
	}

	result, err := r.geocoder.Geocode(ctx, location, geocode.Bias{Label: scope.Label, BBox: scope.BBox})
	switch {
	case errors.Is(err, geocode.ErrNotFound):
		return nil, nil
	case err != nil:
		log.Printf("geocoding %q: %v", cacheKey, err)
		return nil, nil
	}

	if err := r.store.CacheGeocode(ctx, cacheKey, result); err != nil {
		log.Printf("caching geocode result for %q: %v", cacheKey, err)
	}
	if r.points != nil {
		r.points.Put(cacheKey, result.Point)
	}
	return &result.Point, nil
}
