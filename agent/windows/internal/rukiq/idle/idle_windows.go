//go:build windows

package idle

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procGetLastInputInfo = user32.NewProc("GetLastInputInfo")
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procGetTickCount     = kernel32.NewProc("GetTickCount")
)

// lastInputInfo mirrors the Win32 LASTINPUTINFO struct.
type lastInputInfo struct {
	cbSize uint32
	dwTime uint32 // tick count (ms) of the last input event
}

type windowsProvider struct {
	threshold time.Duration
}

// New returns a Windows idle provider that reports idle after no input for the
// given threshold.
func New(threshold time.Duration) Provider {
	return &windowsProvider{threshold: threshold}
}

// IsIdle compares the system tick count with the last input tick. The uint32
// subtraction wraps correctly across the ~49.7-day GetTickCount rollover.
func (p *windowsProvider) IsIdle() bool {
	lii := lastInputInfo{}
	lii.cbSize = uint32(unsafe.Sizeof(lii))

	r, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&lii)))
	if r == 0 {
		return false // call failed — assume active rather than over-report idle
	}

	tick, _, _ := procGetTickCount.Call()
	idleMs := uint32(tick) - lii.dwTime
	return time.Duration(idleMs)*time.Millisecond >= p.threshold
}
