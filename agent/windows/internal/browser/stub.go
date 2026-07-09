//go:build !windows

package browser

import "context"

type stubImpl struct{}

func newImpl() impl { return &stubImpl{} }

func (s *stubImpl) poll(ctx context.Context) { _ = ctx }

func (s *stubImpl) drain() []TabSession { return nil }
