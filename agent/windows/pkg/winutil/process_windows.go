//go:build windows

package winutil

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const maxPath = 260

// kernel32 process procs, resolved once at package load rather than on every
// queryProcessImageName call (invoked for the foreground window every 5s).
var (
	modKernel32                    = windows.NewLazySystemDLL("kernel32.dll")
	procOpenProcess                = modKernel32.NewProc("OpenProcess")
	procQueryFullProcessImageNameW = modKernel32.NewProc("QueryFullProcessImageNameW")
	procCloseHandle                = modKernel32.NewProc("CloseHandle")
)

// QueryProcessImageName returns the full executable path for a PID.
func QueryProcessImageName(pid uint32) string {
	return queryProcessImageName(pid)
}

func queryProcessImageName(pid uint32) string {
	const processQueryLimited = 0x1000
	handle, _, _ := procOpenProcess.Call(processQueryLimited, 0, uintptr(pid))
	if handle == 0 {
		return ""
	}
	defer procCloseHandle.Call(handle)

	buf := make([]uint16, maxPath)
	size := uint32(len(buf))
	ret, _, _ := procQueryFullProcessImageNameW.Call(
		handle,
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if ret == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}
