//go:build windows

package service

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// InstallStartupRun registers the agent to start at user logon (no Admin required).
func InstallStartupRun(exePath, configPath string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create run key: %w", err)
	}
	defer k.Close()

	cmd, err := LogonStartupCommand(exePath, configPath)
	if err != nil {
		return err
	}
	if err := k.SetStringValue(serviceName, cmd); err != nil {
		return err
	}
	return nil
}

// RemoveStartupRun removes logon startup entry.
func RemoveStartupRun() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	_ = k.DeleteValue(serviceName)
	return nil
}
