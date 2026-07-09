// Package sysinfo reports basic host identity (hostname, platform, OS version)
// for device enrollment. Platform is fixed to "windows" — this is the Windows
// agent's identity even when cross-compiled from another OS for development.
package sysinfo

import "os"

// Platform is the value sent to the server's enroll endpoint. It MUST be one of
// the server's allowed values (packages/shared-types Platform enum: "win" |
// "mac" | "linux") — the Device model rejects anything else, which would fail
// enrollment. "win" is the Windows value (matches the win32 -> win mapping).
const Platform = "win"

// Hostname returns the machine hostname, or "unknown-host" if it can't be read.
func Hostname() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "unknown-host"
	}
	return h
}

// OSVersion returns a human-readable OS version string (best effort).
func OSVersion() string {
	return osVersion()
}
