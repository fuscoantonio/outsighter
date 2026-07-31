package event

import (
	"context"
	"errors"
	"log"
	"strings"

	"vita/internal/analysis"
	"vita/internal/collector"
	"vita/internal/event/store"
	"vita/internal/geocode"
)

type Resolver struct {
	store    *store.Store
	geocoder geocode.Geocoder
}

func NewResolver(eventStore *store.Store, geocoder geocode.Geocoder) *Resolver {
	return &Resolver{store: eventStore, geocoder: geocoder}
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

	cached, err := r.store.CachedGeocode(ctx, cacheKey)
	if err != nil {
		log.Printf("reading geocode cache for %q: %v", cacheKey, err)
		return nil
	}
	if cached != nil {
		return cached
	}

	result, err := r.geocoder.Geocode(ctx, location, geocode.Bias{Label: scope.Label, BBox: scope.BBox})
	switch {
	case errors.Is(err, geocode.ErrNotFound):
		return nil
	case err != nil:
		log.Printf("geocoding %q: %v", cacheKey, err)
		return nil
	}

	if err := r.store.CacheGeocode(ctx, cacheKey, result); err != nil {
		log.Printf("caching geocode result for %q: %v", cacheKey, err)
	}
	return &result.Point
}
