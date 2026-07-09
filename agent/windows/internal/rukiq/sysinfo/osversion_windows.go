//go:build windows

package sysinfo

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// osVersion reads the real Windows version via RtlGetVersion (which, unlike
// GetVersionEx, is not subject to application-manifest version shimming).
func osVersion() string {
	v := windows.RtlGetVersion()
	if v == nil {
		return "Windows"
	}
	return fmt.Sprintf("Windows %d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
}
