package logger

import (
	"fmt"
	"os"
	"path/filepath"
)

// OpenLogFile opens agent.log for append in dataDir/logs.
func OpenLogFile(dataDir string) (*os.File, string, error) {
	logDir := filepath.Join(dataDir, "logs")
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		return nil, "", err
	}
	path := filepath.Join(logDir, "agent.log")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, "", fmt.Errorf("open log %q: %w", path, err)
	}
	return f, path, nil
}
