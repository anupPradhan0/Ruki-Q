package service

import "context"

// Poller collectors need frequent foreground sampling between collect ticks.
type Poller interface {
	Collector
	Poll(ctx context.Context)
}
