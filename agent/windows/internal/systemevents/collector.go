package systemevents

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"rukiq/agent/pkg/jsonutil"
	"rukiq/agent/pkg/logger"
)

// Collector records power, session, and display events.
type Collector struct {
	log  *logger.Logger
	impl impl
	mu   sync.Mutex
}

// NewCollector creates a system events collector.
func NewCollector(log *logger.Logger) *Collector {
	return &Collector{log: log, impl: newImpl()}
}

func (c *Collector) Name() string { return "systemevents" }

// Start begins native event listening (Windows).
func (c *Collector) Start(ctx context.Context) {
	c.impl.start(ctx, c.log)
}

// Collect returns events since the last collect.
func (c *Collector) Collect(ctx context.Context) (json.RawMessage, error) {
	_ = ctx
	c.mu.Lock()
	defer c.mu.Unlock()
	events := c.impl.drain()
	report := Report{
		Events:      events,
		CollectedAt: time.Now().UTC(),
	}
	return jsonutil.Marshal(report)
}
