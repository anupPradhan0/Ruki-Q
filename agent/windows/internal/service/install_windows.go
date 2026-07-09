//go:build windows

package service

import (
	"fmt"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// UninstallService removes the Windows service registration.
func UninstallService() error {
	m, err := mgr.Connect()
	if err != nil {
		if isSCMAccessDenied(err) {
			return nil
		}
		return fmt.Errorf("connect service manager: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		if isServiceNotInstalled(err) {
			return nil
		}
		return fmt.Errorf("open service: %w", err)
	}
	defer s.Close()

	if err := s.Delete(); err != nil {
		return fmt.Errorf("delete service: %w", err)
	}
	return nil
}

// RunningAsService reports whether the process was started by SCM.
func RunningAsService() (bool, error) {
	return svc.IsWindowsService()
}
