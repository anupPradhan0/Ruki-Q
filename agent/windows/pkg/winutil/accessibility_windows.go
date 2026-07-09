//go:build windows

package winutil

import "strings"

// accessibleExtras returns best-effort document path / URL for the foreground
// window using ONLY safe title heuristics.
//
// It previously walked the MSAA/IAccessible tree (oleacc.dll) to pull the
// document name + URL, but it dispatched the COM vtable methods by casting the
// raw method address to a Go func value and calling it directly. That is not a
// valid way to call a __stdcall COM method from Go — it corrupts the call frame
// and faults the whole process (access violation 0xc0000005) on certain
// windows. Because that is a hard fault, not a Go panic, recover() cannot catch
// it, so a single bad foreground window would crash the agent.
//
// The MSAA-derived document/URL was "best effort" and unreliable anyway; the
// reliable source of per-site browser URLs is the browser extension. So we drop
// the COM path entirely and keep only the safe title-based fallbacks. The
// agent's activity pipeline needs just the app + window title, both of which
// come from the safe Win32 calls in foreground_windows.go.
func accessibleExtras(hwnd uintptr, title, exeBase string) (inner, docPath, url string) {
	_ = hwnd
	inner = title
	docPath = guessDocFromTitle(title, exeBase)
	url = ""
	return inner, docPath, url
}

// guessDocFromTitle extracts a "file.ext"-looking tail from a window title
// (e.g. an editor showing a path), using only string inspection.
func guessDocFromTitle(title, exe string) string {
	if strings.Contains(title, `\`) || strings.Contains(title, `/`) {
		if idx := strings.LastIndexAny(title, `\/`); idx >= 0 && idx < len(title)-1 {
			candidate := title[idx+1:]
			if strings.Contains(candidate, ".") {
				return candidate
			}
		}
	}
	_ = exe
	return ""
}
