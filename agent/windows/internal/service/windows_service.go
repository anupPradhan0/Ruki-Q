//go:build windows

package service

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	serviceName        = "Ruki-Q"
	serviceDisplayName = "Ruki-Q"
	serviceDescription = "Ruki-Q agent — app/browser/screenshot timeline and system events."
)

// ServiceName is the Windows SCM service name.
func ServiceName() string { return serviceName }

// ServiceDisplayName is the friendly name shown in services.msc and Task Manager.
func ServiceDisplayName() string { return serviceDisplayName }

// InstallService registers the agent as a Windows service with config in the command line.
func InstallService(exePath, configPath string) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect service manager: %w", err)
	}
	defer m.Disconnect()

	if s, err := m.OpenService(serviceName); err == nil {
		_ = s.Close()
		return fmt.Errorf("service %q already exists — run uninstall-service first", serviceName)
	}

	cfg := mgr.Config{
		DisplayName:      serviceDisplayName,
		Description:      serviceDescription,
		StartType:        mgr.StartAutomatic,
		ServiceStartName: "LocalSystem",
	}

	// exepath must be the binary only; -config is passed as service command-line args (os.Args).
	s, err := m.CreateService(serviceName, exePath, cfg, "-config", configPath)
	if err != nil {
		return fmt.Errorf("create service: %w", err)
	}
	defer s.Close()
	return nil
}

// StartService starts the Windows service and waits until Running.
func StartService() error {
	return StartServiceAndWait(15 * time.Second)
}

// InstallAndStartService installs (if needed) and starts the background service.
func InstallAndStartService(exePath, configPath string) error {
	err := InstallService(exePath, configPath)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			// Replace broken installs (e.g. old bug: full cmdline used as binary path).
			if e := UninstallService(); e != nil {
				return fmt.Errorf("reinstall: remove old service: %w", e)
			}
			if e := InstallService(exePath, configPath); e != nil {
				return e
			}
			return StartService()
		}
		return err
	}
	return StartService()
}

// RunAsService executes the agent under the Service Control Manager.
func RunAsService(name string, handler svc.Handler) error {
	return svc.Run(name, handler)
}
