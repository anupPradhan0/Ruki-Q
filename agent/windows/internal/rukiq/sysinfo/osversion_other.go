//go:build !windows

package sysinfo

// osVersion is a stub for non-Windows dev builds (the real agent runs on Windows).
func osVersion() string { return "Windows" }
