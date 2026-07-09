//go:build !windows

package winutil

import (
	"os"
	"path/filepath"
)

// ProgramDataDir returns a temp-based path when not on Windows (cross-compile dev only).
func ProgramDataDir(subdir string) (string, error) {
	return filepath.Join(os.TempDir(), subdir), nil
}

// ExpandEnv expands environment variables.
func ExpandEnv(s string) string {
	if s == "" {
		return s
	}
	return os.ExpandEnv(s)
}
