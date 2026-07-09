package apptimeline

import (
	"context"

	"rukiq/agent/internal/sessionutil"
)

type impl interface {
	poll(ctx context.Context, t *sessionutil.Tracker)
}
