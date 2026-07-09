//go:build !windows

package service

// AcquireSingleInstance is a no-op on non-Windows builds (the dev/cross-compile
// path). The single-instance guard only matters for the Windows autostart, which
// can fire two launchers at one logon.
func AcquireSingleInstance() (release func(), ok bool) { return func() {}, true }
