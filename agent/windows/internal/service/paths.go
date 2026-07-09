package service

import (
	"fmt"
	"os"
	"path/filepath"
)

// AbsPath returns an absolute, cleaned path (resolves relative paths against cwd).
func AbsPath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("empty path")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}

// ResolveConfigPath returns an absolute path to the YAML config file.
func ResolveConfigPath(path string) (string, error) {
	if path == "" {
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		path = filepath.Join(filepath.Dir(exe), "configs", "config.yaml")
	}
	return AbsPath(path)
}
