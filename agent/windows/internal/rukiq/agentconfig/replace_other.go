//go:build !windows

package agentconfig

import "os"

// replaceFile atomically replaces dst with tmp. On POSIX os.Rename is already an
// atomic replace over an existing file, so no special handling is needed (this
// path exists so the package cross-compiles for Linux/macOS dev builds).
func replaceFile(tmp, dst string) error {
	return os.Rename(tmp, dst)
}
