//go:build windows

package service

import (
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows/registry"

	"rukiq/agent/pkg/winutil"
)

// legacyBrand describes a pre-Ruki-Q agent identity whose autostart entries and
// files must be purged on (re)install. Ruki-Q (the CURRENT brand) is
// intentionally NOT listed here — InstallEasy re-registers it.
type legacyBrand struct {
	// task is the Scheduled-Task name AND the HKCU Run-key value name (both use
	// the same brand string in every historical build).
	task string
	// exe is the process image name (with .exe) to taskkill.
	exe string
	// folder is the install/config folder leaf under LocalAppData / ProgramData /
	// Roaming AppData.
	folder string
}

// legacyBrands is every shipped-then-renamed Windows agent identity. The app was
// "Devmon" → "Qyora" → "Ruki-Q"/"TrackQ" → "Ruki-Q"; an employee upgraded
// across a rename would otherwise keep running the OLD agent too (a second black
// console window at logon + duplicated telemetry). Note Ruki-Q's asymmetry:
// its folder is "Ruki-Q" but its task/process are "Ruki-Q-Agent".
var legacyBrands = []legacyBrand{
	{task: "TrackQ", exe: "TrackQ.exe", folder: "TrackQ"},
	{task: "Ruki-Q-Agent", exe: "Ruki-Q-Agent.exe", folder: "Ruki-Q"},
	{task: "Qyora", exe: "Qyora.exe", folder: "Qyora"},
	{task: "Devmon", exe: "Devmon.exe", folder: "Devmon"},
}

// RemoveLegacyAutostart purges every pre-rebrand agent so an upgraded machine
// never runs two agents at once. For each old brand it removes the scheduled
// task, kills the running process, deletes the HKCU Run-key autostart value, and
// removes the install/config folders. Every step is best-effort (a missing
// artifact is not an error) and must never block the install.
func RemoveLegacyAutostart() {
	for _, b := range legacyBrands {
		_ = exec.Command("schtasks", "/Delete", "/TN", b.task, "/F").Run()
		_ = exec.Command("taskkill", "/IM", b.exe, "/F").Run()
		removeRunValue(b.task)
		removeLegacyFolders(b.folder)
	}
}

// removeRunValue deletes a single HKCU …\Run autostart entry by value name.
func removeRunValue(name string) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_ = k.DeleteValue(name)
}

// removeLegacyFolders deletes an old brand's install + config folders from every
// location a historical build could have used (LocalAppData, ProgramData, and
// Roaming AppData for config.json).
func removeLegacyFolders(leaf string) {
	for _, fn := range []func(string) (string, error){winutil.LocalAppDataDir, winutil.ProgramDataDir} {
		if d, err := fn(leaf); err == nil && d != "" {
			_ = os.RemoveAll(d)
		}
	}
	if appdata := os.Getenv("APPDATA"); appdata != "" {
		_ = os.RemoveAll(filepath.Join(appdata, leaf))
	}
}
