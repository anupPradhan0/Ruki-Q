//go:build windows

package service

import (
	"errors"
	"strings"

	"golang.org/x/sys/windows"
)

func isSCMAccessDenied(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "access is denied")
}

func isServiceNotInstalled(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "does not exist") ||
		strings.Contains(s, "marked for deletion") ||
		strings.Contains(s, "cannot find")
}
