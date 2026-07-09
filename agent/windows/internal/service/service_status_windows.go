//go:build windows

package service

import (
	"fmt"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// PrintServiceStatus reports whether the agent service is installed and running.
func PrintServiceStatus() error {
	m, err := mgr.Connect()
	if err != nil {
		if isSCMAccessDenied(err) {
			fmt.Println("Windows service: (skipped — run as Administrator to view)")
			return nil
		}
		return fmt.Errorf("connect service manager: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		if isServiceNotInstalled(err) {
			fmt.Println("Windows service: NOT installed (easy mode uses Task Scheduler)")
			return nil
		}
		return fmt.Errorf("open service: %w", err)
	}
	defer s.Close()

	st, err := s.Query()
	if err != nil {
		return err
	}
	cfg, err := s.Config()
	if err != nil {
		return err
	}

	fmt.Println("Windows service: installed")
	fmt.Printf("  Name:    %s\n", serviceName)
	fmt.Printf("  Display: %s\n", serviceDisplayName)
	fmt.Printf("  State:   %s\n", serviceStateName(st.State))
	fmt.Printf("  Binary:  %s\n", cfg.BinaryPathName)
	return nil
}

func serviceStateName(state svc.State) string {
	switch state {
	case svc.Stopped:
		return "Stopped"
	case svc.StartPending:
		return "Start Pending"
	case svc.StopPending:
		return "Stop Pending"
	case svc.Running:
		return "Running"
	case svc.ContinuePending:
		return "Continue Pending"
	case svc.PausePending:
		return "Pause Pending"
	case svc.Paused:
		return "Paused"
	default:
		return fmt.Sprintf("Unknown(%d)", state)
	}
}

// StartServiceAndWait starts the service and waits until Running or failure.
func StartServiceAndWait(timeout time.Duration) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()

	if err := s.Start(); err != nil {
		return err
	}

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		st, err := s.Query()
		if err != nil {
			return err
		}
		switch st.State {
		case svc.Running:
			return nil
		case svc.Stopped:
			return fmt.Errorf("service stopped immediately (check %%PROGRAMDATA%%\\Ruki-Q\\data\\logs\\bootstrap.log)")
		}
		time.Sleep(300 * time.Millisecond)
	}
	return fmt.Errorf("service did not reach Running within %s", timeout)
}
