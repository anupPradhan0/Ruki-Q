//go:build windows

package focus

import (
	"strings"

	"rukiq/agent/pkg/winutil"
)

type windowsProvider struct{}

// New returns the Windows foreground-window provider.
func New() Provider { return windowsProvider{} }

// Current reports the focused app (process name without .exe), window title, and
// — for browsers — the address-bar URL. winutil.GetForeground is panic-safe and
// returns a zero value when there is no focused window, which maps to an empty
// App (treated as "no window" upstream).
//
// The URL is read only for browser windows (via UI Automation) and only here, in
// the rukiq reporter's path, so the cost + any flakiness is isolated to this
// pipeline (the legacy collectors keep using the title-derived URL).
func (windowsProvider) Current() Info {
	fg, _ := winutil.GetForeground()
	app := strings.TrimSuffix(strings.ToLower(fg.ProcessName), ".exe")

	url := ""
	if fg.IsBrowser && fg.HWND != 0 {
		// browserURL runs the UIA/COM read on a bounded background worker so a
		// hung browser can never freeze the reporter's sample loop (see
		// urlreader_windows.go). It returns "" on timeout/failure.
		if u := browserURL(fg.HWND); u != "" {
			url = u
		} else {
			url = fg.URL // title-derived fallback
		}
	}
	return Info{App: app, Title: fg.WindowTitle, URL: url}
}
