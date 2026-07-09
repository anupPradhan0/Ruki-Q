//go:build windows

package main

import "rukiq/agent/internal/service"

func isWindowsService() bool {
	ok, err := service.RunningAsService()
	return err == nil && ok
}
