//go:build windows

package winutil

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// DiskVolume describes a logical drive volume.
type DiskVolume struct {
	Letter      string  `json:"letter"`
	Label       string  `json:"label,omitempty"`
	FileSystem  string  `json:"file_system,omitempty"`
	TotalBytes  uint64  `json:"total_bytes"`
	FreeBytes   uint64  `json:"free_bytes"`
	UsedBytes   uint64  `json:"used_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

// EnumerateDiskVolumes returns free/total space for fixed and removable drives.
func EnumerateDiskVolumes() ([]DiskVolume, error) {
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	getLogicalDriveStrings := kernel32.NewProc("GetLogicalDriveStringsW")
	getDiskFreeSpaceEx := kernel32.NewProc("GetDiskFreeSpaceExW")
	getVolumeInformation := kernel32.NewProc("GetVolumeInformationW")

	buf := make([]uint16, 256)
	n, _, err := getLogicalDriveStrings.Call(uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])))
	if n == 0 {
		return nil, fmt.Errorf("GetLogicalDriveStringsW: %w", err)
	}

	drives := parseDriveLetters(buf[:n])
	var out []DiskVolume
	for _, letter := range drives {
		root, _ := windows.UTF16PtrFromString(letter)
		var freeAvail, total, totalFree uint64
		r, _, callErr := getDiskFreeSpaceEx.Call(
			uintptr(unsafe.Pointer(root)),
			uintptr(unsafe.Pointer(&freeAvail)),
			uintptr(unsafe.Pointer(&total)),
			uintptr(unsafe.Pointer(&totalFree)),
		)
		if r == 0 {
			continue
		}
		_ = callErr

		label, fs := volumeMeta(getVolumeInformation, root)
		used := total - freeAvail
		var pct float64
		if total > 0 {
			pct = float64(used) / float64(total) * 100
		}

		out = append(out, DiskVolume{
			Letter:      strings.TrimSuffix(letter, `\`),
			Label:       label,
			FileSystem:  fs,
			TotalBytes:  total,
			FreeBytes:   freeAvail,
			UsedBytes:   used,
			UsedPercent: pct,
		})
	}
	return out, nil
}

func parseDriveLetters(buf []uint16) []string {
	var drives []string
	start := 0
	for i := 0; i < len(buf); i++ {
		if buf[i] == 0 {
			if i > start {
				drives = append(drives, windows.UTF16ToString(buf[start:i]))
			}
			start = i + 1
		}
	}
	return drives
}

func volumeMeta(getVolumeInformation *windows.LazyProc, root *uint16) (label, fs string) {
	volBuf := make([]uint16, 256)
	fsBuf := make([]uint16, 64)
	r, _, _ := getVolumeInformation.Call(
		uintptr(unsafe.Pointer(root)),
		uintptr(unsafe.Pointer(&volBuf[0])),
		uintptr(len(volBuf)),
		0, 0, 0,
		uintptr(unsafe.Pointer(&fsBuf[0])),
		uintptr(len(fsBuf)),
	)
	if r == 0 {
		return "", ""
	}
	return windows.UTF16ToString(volBuf), windows.UTF16ToString(fsBuf)
}
