package collector

import (
	"context"
	"time"
)

type Params struct {
	Since time.Time
}

type Emit func(Document) error

type Collector interface {
	Collect(ctx context.Context, params Params, emit Emit) error
}
