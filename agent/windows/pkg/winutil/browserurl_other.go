//go:build !windows

package winutil

// BrowserURL is a stub for non-Windows dev builds.
func BrowserURL(hwnd uintptr) string { return "" }
