package service

import (
	"context"
	"encoding/json"
)

// Collector gathers a single telemetry domain.
type Collector interface {
	Name() string
	Collect(ctx context.Context) (json.RawMessage, error)
}
