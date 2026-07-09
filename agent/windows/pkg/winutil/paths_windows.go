//go:build windows

package winutil

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// ProgramDataDir returns the agent data root under %PROGRAMDATA%.
func ProgramDataDir(subdir string) (string, error) {
	programData := os.Getenv("PROGRAMDATA")
	if programData == "" {
		var buf [windows.MAX_PATH]uint16
		n, err := windows.GetEnvironmentVariable(
			windows.StringToUTF16Ptr("PROGRAMDATA"),
			&buf[0],
			uint32(len(buf)),
		)
		if err != nil || n == 0 {
			return "", err
		}
		programData = windows.UTF16ToString(buf[:n])
	}
	return filepath.Join(programData, subdir), nil
}

// ExpandEnv expands Windows environment variables in s.
func ExpandEnv(s string) string {
	if s == "" {
		return s
	}
	return os.ExpandEnv(s)
}
