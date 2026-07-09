//go:build windows

package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	createNoWindow     = 0x08000000
	detachedProcess    = 0x00000008
	createNewProcGroup = 0x00000200
)

// HiddenAgentStartScript is the PowerShell used to start the agent without a console window.
func HiddenAgentStartScript(exePath, configPath, workDir string) string {
	return fmt.Sprintf(
		`Start-Process -LiteralPath %s -ArgumentList '-config',%s,'-background' -WorkingDirectory %s -WindowStyle Hidden`,
		psQuote(exePath), psQuote(configPath), psQuote(workDir),
	)
}

// ScheduledTaskCommand returns the schtasks /TR value (hidden PowerShell launcher).
func ScheduledTaskCommand(exePath, configPath string) (string, error) {
	exePath, err := AbsPath(exePath)
	if err != nil {
		return "", err
	}
	configPath, err = AbsPath(configPath)
	if err != nil {
		return "", err
	}
	workDir := filepath.Dir(exePath)
	script := HiddenAgentStartScript(exePath, configPath, workDir)
	inner := strings.ReplaceAll(script, `"`, `\"`)
	return fmt.Sprintf(
		`powershell.exe -NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -Command "%s"`,
		inner,
	), nil
}

// LogonStartupCommand returns the command for HKCU Run (same hidden launcher).
// LogonStartupCommand returns the HKCU Run-key command. It launches the agent
// EXE DIRECTLY (with -background, which hides its console) rather than through a
// PowerShell script, so the fallback autostart has no execution-policy / GPO
// dependency either.
func LogonStartupCommand(exePath, configPath string) (string, error) {
	exePath, err := AbsPath(exePath)
	if err != nil {
		return "", err
	}
	configPath, err = AbsPath(configPath)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`"%s" -background -config "%s"`, exePath, configPath), nil
}

// StartAgentDetached starts the agent as a detached background process.
func StartAgentDetached(exePath, configPath string) error {
	_, err := LaunchBackground(exePath, configPath)
	return err
}

// LaunchBackground starts the agent detached (no console). Returns child PID on success.
func LaunchBackground(exePath, configPath string) (int, error) {
	exePath, err := AbsPath(exePath)
	if err != nil {
		return 0, err
	}
	configPath, err = AbsPath(configPath)
	if err != nil {
		return 0, err
	}
	workDir := filepath.Dir(exePath)
	parentPID := os.Getpid()

	LogInstall(configPath, "info", fmt.Sprintf("launch_background parent_pid=%d exe=%s config=%s workdir=%s",
		parentPID, exePath, configPath, workDir))

	pid, err := launchDirect(configPath, exePath, configPath, workDir)
	if err == nil && pid > 0 {
		_ = WriteAgentPID(configPath, pid)
		AppendSpawnLog(configPath, fmt.Sprintf("method=direct parent_pid=%d child_pid=%d exe=%s config=%s",
			parentPID, pid, exePath, configPath))
		go LogSpawnHealth(configPath, pid)
		LogInstall(configPath, "info", fmt.Sprintf("launch_ok method=direct pid=%d", pid))
		return pid, nil
	}

	AppendSpawnLog(configPath, fmt.Sprintf("method=direct failed parent_pid=%d err=%v", parentPID, err))
	LogInstall(configPath, "warn", fmt.Sprintf("direct_launch_failed err=%v trying_powershell", err))

	if psErr := launchViaPowerShell(configPath, exePath, configPath, workDir); psErr != nil {
		LogInstall(configPath, "error", fmt.Sprintf("powershell_launch_failed err=%v", psErr))
		return 0, fmt.Errorf("direct: %v; powershell: %w", err, psErr)
	}
	AppendSpawnLog(configPath, fmt.Sprintf("method=powershell parent_pid=%d exe=%s config=%s tasklist_agent=%v",
		parentPID, exePath, configPath, TasklistHasAgent()))
	LogInstall(configPath, "info", fmt.Sprintf("launch_ok method=powershell tasklist_agent=%v", TasklistHasAgent()))
	return 0, nil
}

func launchDirect(configPath, exePath, cfgPath, workDir string) (int, error) {
	LogInstall(configPath, "info", fmt.Sprintf("spawn_direct exe=%s config=%s workdir=%s", exePath, cfgPath, workDir))
	cmd := exec.Command(exePath, "-config", cfgPath, "-background")
	cmd.Dir = workDir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow | detachedProcess | createNewProcGroup,
	}
	if err := cmd.Start(); err != nil {
		AppendSpawnLog(configPath, fmt.Sprintf("spawn_direct_start_error err=%v", err))
		return 0, err
	}
	pid := cmd.Process.Pid
	_ = cmd.Process.Release()
	return pid, nil
}

func launchViaPowerShell(configPath, exePath, cfgPath, workDir string) error {
	script := HiddenAgentStartScript(exePath, cfgPath, workDir)
	LogInstall(configPath, "info", fmt.Sprintf("spawn_powershell script=%s", script))
	cmd := exec.Command(
		"powershell.exe",
		"-NoProfile",
		"-ExecutionPolicy", "Bypass",
		"-WindowStyle", "Hidden",
		"-Command", script,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	time.Sleep(2 * time.Second)
	return nil
}

func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
