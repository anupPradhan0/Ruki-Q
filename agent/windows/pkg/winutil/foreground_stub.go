//go:build !windows

package winutil

import "errors"

var errWindowsOnly = errors.New("requires windows")

// ForegroundInfo is empty on non-Windows builds.
type ForegroundInfo struct {
	HWND         uintptr
	WindowTitle  string
	PID          uint32
	ProcessName  string
	Executable   string
	DocumentPath string
	URL          string
	InnerTitle   string
	IsBrowser    bool
	BrowserName  string
}

// GetForeground returns an error on non-Windows.
func GetForeground() (ForegroundInfo, error) {
	return ForegroundInfo{}, errWindowsOnly
}
