//go:build windows

package service

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// singletonMutexName is the per-session named mutex that marks a running agent.
// Local\ scope = per-logon-session, which is exactly right: two autostart
// launchers (scheduled task + Run key) firing at one logon land in the same
// session, so the second sees the mutex and bows out.
const singletonMutexName = `Local\Ruki-Q-AgentSingleton`

// AcquireSingleInstance creates the agent's named mutex so only ONE agent
// process runs per logon session.
//
// Autostart now registers BOTH a scheduled task and an HKCU Run-key entry (the
// Run key is needed because the task's -AtLogOn trigger does not reliably fire
// after a Windows "Fast Startup" shutdown). Both can fire at the same logon, so
// without a guard two agents would run and double-report. This mutex makes the
// second launch exit cleanly.
//
// Returns (release, true) when this process is the sole instance — defer release
// for shutdown. Returns (nil, false) when another instance already holds it —
// the caller should exit. It FAILS OPEN: on any API error it returns
// (no-op, true) so a mutex hiccup can never stop monitoring.
func AcquireSingleInstance() (release func(), ok bool) {
	const errAlreadyExists = 183 // ERROR_ALREADY_EXISTS

	name, err := syscall.UTF16PtrFromString(singletonMutexName)
	if err != nil {
		return func() {}, true
	}

	createMutex := windows.NewLazySystemDLL("kernel32.dll").NewProc("CreateMutexW")
	handle, _, lastErr := createMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if handle == 0 {
		return func() {}, true // fail open
	}

	if errno, isErrno := lastErr.(syscall.Errno); isErrno && int(errno) == errAlreadyExists {
		_ = windows.CloseHandle(windows.Handle(handle))
		return nil, false
	}

	return func() { _ = windows.CloseHandle(windows.Handle(handle)) }, true
}
