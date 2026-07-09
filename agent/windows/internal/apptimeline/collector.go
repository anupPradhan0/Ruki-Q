package apptimeline

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"rukiq/agent/internal/sessionutil"
	"rukiq/agent/pkg/jsonutil"
	"rukiq/agent/pkg/logger"
)

// Collector tracks foreground application sessions.
type Collector struct {
	log     *logger.Logger
	impl    impl
	tracker *sessionutil.Tracker
	mu      sync.Mutex
}

// NewCollector creates an app focus timeline collector.
func NewCollector(log *logger.Logger) *Collector {
	return &Collector{
		log:     log,
		impl:    newImpl(),
		tracker: sessionutil.NewTracker(),
	}
}

func (c *Collector) Name() string { return "apptimeline" }

// Poll samples foreground focus (call every 1–2s).
func (c *Collector) Poll(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.impl.poll(ctx, c.tracker)
}

// Collect flushes closed sessions since last collect.
func (c *Collector) Collect(ctx context.Context) (json.RawMessage, error) {
	_ = ctx
	c.mu.Lock()
	defer c.mu.Unlock()
	c.impl.poll(context.Background(), c.tracker)
	sessions := c.tracker.DrainClosed()
	report := Report{
		Sessions:    sessions,
		CollectedAt: time.Now().UTC(),
	}
	if len(sessions) == 0 {
		return jsonutil.Marshal(report)
	}
	return jsonutil.Marshal(report)
}
