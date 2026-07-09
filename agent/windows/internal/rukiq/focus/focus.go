// Package focus exposes the currently focused application + window title behind
// a small interface, with a Windows implementation (Win32 GetForegroundWindow,
// via pkg/winutil) and a no-op stub for non-Windows dev builds.
package focus

// Info is the focused window's app, title, and (for browsers) URL.
type Info struct {
	// App is the focused process name without its .exe suffix (e.g. "chrome",
	// "code"); empty when nothing is focused (bare desktop).
	App string
	// Title is the focused window title (may be empty).
	Title string
	// URL is the address-bar URL when the focused app is a browser (else "").
	URL string
}

// Provider yields the currently focused window.
type Provider interface {
	Current() Info
}
