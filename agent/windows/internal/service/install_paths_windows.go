//go:build windows

package service

import (
	"fmt"
	"os"
	"path/filepath"

	"rukiq/agent/pkg/winutil"
)

// InstallRoot is the last successful install directory (ProgramData or LocalAppData).
var InstallRoot string

// LocalAppData first — avoids Access Denied when ProgramData was locked by Admin install.
var installRootCandidates = []struct {
	name string
	fn   func(string) (string, error)
}{
	{"LocalAppData", winutil.LocalAppDataDir},
	{"ProgramData", winutil.ProgramDataDir},
}

// ResolveInstallRoot returns a folder where config.yaml and the agent exe can be written.
func ResolveInstallRoot() (string, error) {
	dir, err := firstWritableInstallDir()
	if err != nil {
		return "", err
	}
	InstallRoot = dir
	return dir, nil
}

func firstWritableInstallDir() (string, error) {
	var lastErr error
	for _, c := range installRootCandidates {
		dir, err := c.fn("Ruki-Q")
		if err != nil {
			lastErr = err
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			lastErr = fmt.Errorf("%s: %w", c.name, err)
			continue
		}
		if !dirWritable(dir) {
			lastErr = fmt.Errorf("%s not writable (existing files may be owned by Administrator)", dir)
			continue
		}
		return dir, nil
	}
	if lastErr != nil {
		return "", fmt.Errorf("no writable install folder — use LocalAppData or run INSTALL.bat as Administrator: %w", lastErr)
	}
	return "", fmt.Errorf("no writable install folder")
}

// dirWritable checks the install folder accepts a write. It probes with a
// throwaway temp file and removes it — it must NOT touch config.yaml, which the
// install copies in later: an O_CREATE on config.yaml here left an empty file
// that LoadConfig could read before the real config landed.
func dirWritable(dir string) bool {
	probe := filepath.Join(dir, ".rukiq-write-probe")
	f, err := os.OpenFile(probe, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return false
	}
	_ = f.Close()
	_ = os.Remove(probe)
	return true
}

func writeInstallFile(dir, name string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name), data, perm)
}

func tryWriteInstallFile(name string, data []byte, perm os.FileMode) (dir string, err error) {
	var lastErr error
	for _, c := range installRootCandidates {
		d, e := c.fn("Ruki-Q")
		if e != nil {
			lastErr = e
			continue
		}
		if e := writeInstallFile(d, name, data, perm); e != nil {
			lastErr = e
			continue
		}
		InstallRoot = d
		return d, nil
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("cannot write %s to install folder", name)
}
