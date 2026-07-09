//go:build !windows

package apptimeline

import (
	"context"

	"rukiq/agent/internal/sessionutil"
)

type stubImpl struct{}

func newImpl() impl { return &stubImpl{} }

func (s *stubImpl) poll(ctx context.Context, t *sessionutil.Tracker) {
	_ = ctx
	_ = t
}
