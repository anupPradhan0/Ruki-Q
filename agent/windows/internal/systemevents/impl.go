package systemevents

import (
	"context"

	"rukiq/agent/pkg/logger"
)

type impl interface {
	start(ctx context.Context, log *logger.Logger)
	drain() []Event
}
