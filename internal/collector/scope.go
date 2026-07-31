package collector

import (
	"fmt"
	"time"
)

type Scope struct {
	Kind     string    `yaml:"kind" json:"kind,omitempty"` // area | venue
	Label    string    `yaml:"label" json:"label,omitempty"`
	BBox     []float64 `yaml:"bbox" json:"bbox,omitempty"`
	Timezone string    `yaml:"timezone" json:"timezone,omitempty"`
}

func (s Scope) Location() (*time.Location, error) {
	if s.Timezone == "" {
		return time.UTC, nil
	}

	location, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return time.UTC, fmt.Errorf("loading timezone %q: %w", s.Timezone, err)
	}

	return location, nil
}
