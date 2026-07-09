//go:build !windows

package screenshot

import (
	"context"
	"errors"
)

type stubImpl struct{}

func newImpl() impl { return &stubImpl{} }

func (s *stubImpl) collect(ctx context.Context) (*Capture, error) {
	_ = ctx
	return nil, errors.New("screenshot collector requires windows")
}
