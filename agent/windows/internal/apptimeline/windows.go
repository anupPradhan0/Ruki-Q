//go:build windows

package apptimeline

import (
	"context"
	"time"

	"rukiq/agent/internal/sessionutil"
	"rukiq/agent/pkg/winutil"
)

type windowsImpl struct{}

func newImpl() impl { return &windowsImpl{} }

func (w *windowsImpl) poll(ctx context.Context, t *sessionutil.Tracker) {
	_ = ctx
	fg, err := winutil.GetForeground()
	if err != nil || fg.HWND == 0 {
		return
	}
	if fg.IsBrowser {
		// Browser dwell is tracked by the browser module.
		return
	}
	now := time.Now()
	key := sessionutil.FocusKey{
		PID:          fg.PID,
		WindowTitle:  fg.WindowTitle,
		DocumentPath: fg.DocumentPath,
		URL:          fg.URL,
	}
	t.Update(now, key, func(s *sessionutil.Session) {
		s.PID = fg.PID
		s.ProcessName = fg.ProcessName
		s.ExecutablePath = fg.Executable
		s.WindowTitle = fg.WindowTitle
		s.HWND = fg.HWND
		s.DocumentPath = fg.DocumentPath
		s.URL = fg.URL
		s.InnerTitle = fg.InnerTitle
	})
}
