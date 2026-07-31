package geocode

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("geocode: not found")

type Point struct {
	Longitude float64
	Latitude  float64
}

type Result struct {
	Point        Point
	ResolvedName string
	Provider     string
}

type Bias struct {
	Label string
	BBox  []float64
}

type Geocoder interface {
	Geocode(ctx context.Context, query string, bias Bias) (Result, error)
}
