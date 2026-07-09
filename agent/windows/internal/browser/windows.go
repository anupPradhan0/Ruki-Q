//go:build windows

package browser

import (
	"context"
	"strings"
	"time"

	"rukiq/agent/internal/sessionutil"
	"rukiq/agent/pkg/winutil"
)

type windowsImpl struct {
	tracker *sessionutil.Tracker
}

func newImpl() impl {
	return &windowsImpl{tracker: sessionutil.NewTracker()}
}

func (w *windowsImpl) poll(ctx context.Context) {
	_ = ctx
	fg, err := winutil.GetForeground()
	if err != nil || fg.HWND == 0 || !fg.IsBrowser {
		return
	}
	title := pageTitle(fg.WindowTitle, fg.BrowserName)
	url := fg.URL
	if url == "" {
		url = fg.URL
	}
	key := sessionutil.FocusKey{
		PID:         fg.PID,
		WindowTitle: title,
		URL:         url,
	}
	now := time.Now()
	browser := fg.BrowserName
	t := w.tracker
	t.Update(now, key, func(s *sessionutil.Session) {
		s.PID = fg.PID
		s.ProcessName = fg.ProcessName
		s.ExecutablePath = fg.Executable
		s.WindowTitle = title
		s.HWND = fg.HWND
		s.URL = url
		s.InnerTitle = fg.InnerTitle
		_ = browser
	})
}

func (w *windowsImpl) drain() []TabSession {
	closed := w.tracker.DrainClosed()
	out := make([]TabSession, 0, len(closed))
	for _, s := range closed {
		b := classifyBrowserName(s.ProcessName, s.WindowTitle)
		out = append(out, fromSession(s, b))
	}
	return out
}

func pageTitle(windowTitle, browser string) string {
	title := windowTitle
	switch browser {
	case "chrome":
		if i := strings.LastIndex(title, " - Google Chrome"); i > 0 {
			return title[:i]
		}
	case "edge":
		if i := strings.LastIndex(title, " - Microsoft​ Edge"); i > 0 {
			return title[:i]
		}
		if i := strings.LastIndex(title, " - Microsoft Edge"); i > 0 {
			return title[:i]
		}
	case "firefox":
		if i := strings.LastIndex(title, " — Mozilla Firefox"); i > 0 {
			return title[:i]
		}
		if i := strings.LastIndex(title, " - Mozilla Firefox"); i > 0 {
			return title[:i]
		}
	}
	return title
}

func classifyBrowserName(exe, title string) string {
	if b := winutilBrowserFromExe(exe); b != "" {
		return b
	}
	lower := strings.ToLower(title)
	switch {
	case strings.Contains(lower, "google chrome"):
		return "chrome"
	case strings.Contains(lower, "microsoft edge"):
		return "edge"
	case strings.Contains(lower, "mozilla firefox"):
		return "firefox"
	}
	return "unknown"
}

func winutilBrowserFromExe(exe string) string {
	switch exe {
	case "chrome.exe":
		return "chrome"
	case "msedge.exe":
		return "edge"
	case "firefox.exe":
		return "firefox"
	case "brave.exe":
		return "brave"
	default:
		return ""
	}
}
