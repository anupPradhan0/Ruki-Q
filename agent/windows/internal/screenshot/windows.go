//go:build windows

package screenshot

import (
	"context"
	"time"

	"rukiq/agent/pkg/winutil"
)

type windowsImpl struct{}

func newImpl() impl { return &windowsImpl{} }

func (w *windowsImpl) collect(ctx context.Context) (*Capture, error) {
	_ = ctx

	width, height, pngData, err := winutil.CapturePrimaryDisplayPNG()
	if err != nil {
		return nil, err
	}

	return &Capture{
		Width:       width,
		Height:      height,
		Format:      "png",
		DataBase64:  winutil.PNGToBase64(pngData),
		CollectedAt: time.Now().UTC(),
	}, nil
}
