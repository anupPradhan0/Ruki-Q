//go:build windows

package service

import (
	"fmt"
	"os"
	"path/filepath"
)

// InstallConfigCopy copies config to ProgramData or LocalAppData (whichever is writable).
func InstallConfigCopy(src string) (string, error) {
	src, err := AbsPath(src)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", fmt.Errorf("read config %q: %w", src, err)
	}
	dir, err := tryWriteInstallFile("config.yaml", data, 0o644)
	if err != nil {
		return "", fmt.Errorf("write config: %w", err)
	}
	return filepath.Join(dir, "config.yaml"), nil
}
