//go:build !windows

package systemevents

import (
	"context"

	"rukiq/agent/pkg/logger"
)

type stubImpl struct{}

func newImpl() impl { return &stubImpl{} }

func (s *stubImpl) start(ctx context.Context, log *logger.Logger) {
	_ = ctx
	_ = log
}

func (s *stubImpl) drain() []Event { return nil }
