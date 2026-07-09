// Package idle reports whether the user is currently idle (no keyboard/mouse
// input for longer than a threshold), behind a small interface with a Windows
// implementation (Win32 GetLastInputInfo) and a stub for non-Windows builds.
package idle

// Provider reports whether the user is currently idle.
type Provider interface {
	IsIdle() bool
}
