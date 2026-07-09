//go:build windows

package fingerprint

import "golang.org/x/sys/windows/registry"

// machineID reads HKLM\SOFTWARE\Microsoft\Cryptography\MachineGuid — a stable,
// per-install GUID that survives reboots and most updates. Forced to the 64-bit
// view so a 32-bit agent build still reads the real key (not the WOW6432 node).
func machineID() string {
	k, err := registry.OpenKey(
		registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Cryptography`,
		registry.QUERY_VALUE|registry.WOW64_64KEY,
	)
	if err != nil {
		return ""
	}
	defer k.Close()

	guid, _, err := k.GetStringValue("MachineGuid")
	if err != nil {
		return ""
	}
	return guid
}
