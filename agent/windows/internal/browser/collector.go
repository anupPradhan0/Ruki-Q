package browser

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"rukiq/agent/pkg/jsonutil"
	"rukiq/agent/pkg/logger"
)

// Collector tracks active browser tab sessions with dwell time.
type Collector struct {
	log     *logger.Logger
	impl    impl
	mu      sync.Mutex
}

// NewCollector creates a browser timeline collector.
func NewCollector(log *logger.Logger) *Collector {
	return &Collector{log: log, impl: newImpl()}
}

func (c *Collector) Name() string { return "browser" }

// Poll samples the active browser tab (call every 1–2s).
func (c *Collector) Poll(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.impl.poll(ctx)
}

// Collect returns closed browser sessions since last collect.
func (c *Collector) Collect(ctx context.Context) (json.RawMessage, error) {
	_ = ctx
	c.mu.Lock()
	defer c.mu.Unlock()
	c.impl.poll(context.Background())
	sessions := c.impl.drain()
	report := Report{
		Sessions:    sessions,
		CollectedAt: time.Now().UTC(),
	}
	return jsonutil.Marshal(report)
}
