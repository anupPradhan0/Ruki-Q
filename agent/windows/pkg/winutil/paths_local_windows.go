//go:build windows

package winutil

import (
	"fmt"
	"os"
	"path/filepath"
)

// LocalAppDataDir returns %LOCALAPPDATA%\subdir (writable without Administrator).
func LocalAppDataDir(subdir string) (string, error) {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return "", fmt.Errorf("LOCALAPPDATA not set")
	}
	return filepath.Join(local, subdir), nil
}
