package screenshot

import (
	"context"
	"encoding/json"

	"rukiq/agent/pkg/jsonutil"
	"rukiq/agent/pkg/logger"
)

// Collector captures the primary display via GDI (user32/gdi32).
type Collector struct {
	log  *logger.Logger
	impl impl
}

// NewCollector creates a screenshot collector (disabled by default in config).
func NewCollector(log *logger.Logger) *Collector {
	return &Collector{log: log, impl: newImpl()}
}

func (c *Collector) Name() string { return "screenshot" }

func (c *Collector) Collect(ctx context.Context) (json.RawMessage, error) {
	cap, err := c.impl.collect(ctx)
	if err != nil {
		return nil, err
	}
	return jsonutil.Marshal(cap)
}
