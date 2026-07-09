//go:build !windows

package main

import (
	"fmt"

	"rukiq/agent/pkg/logger"
)

func handleWindowsCLI(install, installService, uninstall, status, launchBackground, registerLogonTask, diagnose bool, configPath string, log *logger.Logger) (bool, error) {
	_ = install
	_ = installService
	_ = uninstall
	_ = status
	_ = launchBackground
	_ = registerLogonTask
	_ = diagnose
	_ = configPath
	_ = log
	if launchBackground || registerLogonTask || diagnose {
		return true, fmt.Errorf("launch-background, register-logon-task, and diagnose require Windows")
	}
	return false, nil
}
