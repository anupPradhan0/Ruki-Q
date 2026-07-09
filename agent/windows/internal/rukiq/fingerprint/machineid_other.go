//go:build !windows

package fingerprint

// machineID is a stub for non-Windows dev builds; Collect() falls back to the
// hostname-derived id.
func machineID() string { return "" }
