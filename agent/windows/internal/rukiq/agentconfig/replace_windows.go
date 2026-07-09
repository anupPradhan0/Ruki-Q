//go:build windows

package agentconfig

import "golang.org/x/sys/windows"

// replaceFile atomically replaces dst with tmp using MoveFileEx. Plain
// os.Rename fails on Windows when dst already exists, which is why the old code
// did Remove(dst)+Rename(tmp,dst) — a sequence that loses the file if the
// process dies between the two steps. MoveFileEx with MOVEFILE_REPLACE_EXISTING
// is a single atomic swap; MOVEFILE_WRITE_THROUGH flushes it to disk so the new
// credentials survive a power loss right after enrollment.
func replaceFile(tmp, dst string) error {
	from, err := windows.UTF16PtrFromString(tmp)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to,
		windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}
