//go:build windows

package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const installedExeName = "Ruki-Q.exe"

// InstallBinaryCopy installs agent exe to a writable ProgramData or LocalAppData folder.
func InstallBinaryCopy(src string) (string, error) {
	src, err := AbsPath(src)
	if err != nil {
		return "", err
	}

	StopOtherAgentProcesses()
	time.Sleep(300 * time.Millisecond)

	in, err := os.Open(src)
	if err != nil {
		return "", fmt.Errorf("open source exe: %w", err)
	}
	defer in.Close()

	data, err := io.ReadAll(in)
	if err != nil {
		return "", err
	}

	dir, err := tryWriteInstallFile(installedExeName, data, 0o755)
	if err != nil {
		return "", fmt.Errorf("install binary: %w", err)
	}
	return filepath.Join(dir, installedExeName), nil
}

func waitForAgentProcess(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if isAgentProcessRunning() {
			return true
		}
		time.Sleep(400 * time.Millisecond)
	}
	return false
}
