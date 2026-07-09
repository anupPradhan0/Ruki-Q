//go:build windows

package service

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"rukiq/agent/pkg/winutil"
)

// AppendBootstrapLog writes install/startup errors to ProgramData (visible when service fails silently).
func AppendBootstrapLog(msg string) {
	dir := bootstrapLogDir()
	if dir == "" {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.OpenFile(filepath.Join(dir, "bootstrap.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), msg)
}

func bootstrapLogDir() string {
	if InstallRoot != "" {
		return filepath.Join(InstallRoot, "data", "logs")
	}
	for _, c := range installRootCandidates {
		dir, err := c.fn("Ruki-Q")
		if err != nil {
			continue
		}
		logDir := filepath.Join(dir, "data", "logs")
		if err := os.MkdirAll(logDir, 0o755); err != nil {
			continue
		}
		return logDir
	}
	dir, err := winutil.ProgramDataDir(filepath.Join("Ruki-Q", "data", "logs"))
	if err != nil {
		return ""
	}
	return dir
}
