//go:build windows

package service

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

// StopOtherAgentProcesses ends other Ruki-Q.exe instances, never the current PID.
func StopOtherAgentProcesses() {
	self := os.Getpid()
	script := fmt.Sprintf(
		`Get-Process -Name Ruki-Q -ErrorAction SilentlyContinue | Where-Object { $_.Id -ne %d } | Stop-Process -Force -ErrorAction SilentlyContinue`,
		self,
	)
	_ = exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script).Run()
	// Fallback if PowerShell unavailable
	if self > 0 {
		_ = exec.Command("taskkill", "/F", "/FI", "PID ne "+strconv.Itoa(self), "/IM", installedExeName).Run()
	}
}
