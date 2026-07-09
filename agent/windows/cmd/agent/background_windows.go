//go:build windows

package main

import (
	"syscall"
)

// hideConsoleWindow hides the console window and fully detaches the process
// from it. After this call the agent runs with no console: the window closes
// on its own, and closing any console window can never kill the process.
//
// ShowWindow(SW_HIDE) alone is not enough — it hides the window but the process
// stays attached to the console. Windows (or the user) can un-hide it, and
// closing it sends CTRL_CLOSE_EVENT which kills the agent. FreeConsole()
// removes the attachment entirely, which is the correct fix for a
// CONSOLE-subsystem binary launched by the scheduled task or HKCU Run key.
func hideConsoleWindow() {
	const swHide = 0

	kernel32, err := syscall.LoadDLL("kernel32.dll")
	if err != nil {
		return
	}
	freeConsole, err := kernel32.FindProc("FreeConsole")
	if err != nil {
		return
	}

	// Hide the window before detaching to suppress any brief visible flash.
	user32, _ := syscall.LoadDLL("user32.dll")
	if user32 != nil {
		if getConsoleWindow, _ := user32.FindProc("GetConsoleWindow"); getConsoleWindow != nil {
			if showWindow, _ := user32.FindProc("ShowWindow"); showWindow != nil {
				hwnd, _, _ := getConsoleWindow.Call()
				if hwnd != 0 {
					_, _, _ = showWindow.Call(hwnd, uintptr(swHide))
				}
			}
		}
	}

	// Detach from the console entirely. The console window (if it was briefly
	// visible) closes automatically — no process owns it anymore.
	// After this, os.Stdout/os.Stderr writes targeting the console silently
	// fail; all log output goes to the agent log file instead.
	_, _, _ = freeConsole.Call()
}
