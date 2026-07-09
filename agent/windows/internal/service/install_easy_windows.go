//go:build windows

package service

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"os"

	"rukiq/agent/internal/api"
)

// InstallWarning is set when install succeeds but the server was unreachable at install time.
var InstallWarning string

// InstallEasy removes any Windows service, registers logon startup, starts the agent
// in the user session (best for Task Manager visibility and data collection).
func InstallEasy(exePath, configPath string) error {
	InstallWarning = ""
	exePath, err := AbsPath(exePath)
	if err != nil {
		return err
	}
	configPath, err = AbsPath(configPath)
	if err != nil {
		return err
	}

	RemoveLegacyAutostart() // clean up any pre-rebrand "Ruki-Q-Agent" install
	StopOtherAgentProcesses()
	time.Sleep(300 * time.Millisecond)

	progConfig, err := InstallConfigCopy(configPath)
	if err != nil {
		return err
	}

	installedExe, err := InstallBinaryCopy(exePath)
	if err != nil {
		return fmt.Errorf("install binary: %w", err)
	}
	exePath = installedExe

	_ = RemoveStartupRun()
	_ = RemoveScheduledTask()
	_ = UninstallService()

	if err := RegisterLogonAutostart(exePath, progConfig); err != nil {
		return err
	}

	// Belt-and-suspenders: Fast Startup (hiberboot) turns "Shut down" into a
	// hybrid hibernate whose resume can skip the logon event the scheduled task
	// waits for. The Run-key autostart above already survives it; this best-effort
	// step removes the root cause entirely when we happen to run elevated. It's a
	// logged no-op without admin, so it never blocks a normal user install.
	DisableFastStartup(progConfig)

	// Pre-authorize the agent in Windows Firewall so it never trips the per-user
	// "Allow access?" prompt (denying it can block connectivity). Needs admin, so
	// best-effort: without elevation the one-time prompt still appears and the
	// employee can accept it.
	AllowFirewall(exePath, progConfig)

	// Best-effort: whitelist the agent in Microsoft Defender so its real-time /
	// behavior monitoring never quarantines or kills the silent background
	// process (a screen-capturing, window-tracking, network-beaconing agent is a
	// classic AV false positive). Add-MpPreference is admin-only BY WINDOWS DESIGN
	// — an app cannot exempt itself from AV without elevation — so without admin
	// this is a logged no-op and the exclusion must come from an elevated install
	// or a centrally-pushed Defender/Intune/GPO policy.
	AllowDefender(exePath, progConfig)

	LogInstall(progConfig, "info", "InstallEasy starting detached agent")
	if err := StartAgentDetached(exePath, progConfig); err != nil {
		LogInstall(progConfig, "error", "InstallEasy start failed: "+err.Error())
		return fmt.Errorf("start agent: %w", err)
	}
	logPath := filepath.Join(filepath.Dir(progConfig), "data", "logs", "agent.log")
	started := time.Now()
	if !waitForAgentProcess(15 * time.Second) && !agentLogUpdatedSince(logPath, started) {
		AppendBootstrapLog("agent process exited shortly after install (see agent.log)")
		return fmt.Errorf("agent did not stay running — check %s and ensure Linux server is running (make live)", logPath)
	}

	cfg, err := LoadConfig(progConfig)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := api.ProbeServer(cfg.Server); err != nil {
		InstallWarning = fmt.Sprintf("server not reachable at install time: %v (start Linux: make live)", err)
		AppendBootstrapLog("server probe (non-fatal): " + err.Error())
	}
	return nil
}

// DisableFastStartup best-effort turns off Windows Fast Startup (hiberboot) by
// clearing HKLM HiberbootEnabled. Fast Startup makes "Shut down" a hybrid
// hibernate; on the next power-on the agent's -AtLogOn task trigger may not fire.
// Needs admin, so this is intentionally best-effort: on failure it logs and
// returns (the Run-key autostart already covers the Fast Startup case).
func DisableFastStartup(configPath string) {
	cmd := exec.Command("reg", "add",
		`HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Power`,
		"/v", "HiberbootEnabled", "/t", "REG_DWORD", "/d", "0", "/f")
	if out, err := cmd.CombinedOutput(); err != nil {
		LogInstall(configPath, "info", "fast-startup disable skipped (needs admin): "+strings.TrimSpace(string(out)))
		return
	}
	LogInstall(configPath, "info", "fast-startup (hiberboot) disabled")
}

// AllowFirewall best-effort adds a Windows Firewall allow rule for the agent so
// it never trips the per-user "Allow access?" prompt (denying it can block the
// agent's connectivity). Needs admin; a non-elevated install just logs and
// relies on the employee accepting the one-time prompt.
func AllowFirewall(exePath, configPath string) {
	const name = "Ruki-Q Agent"
	// Remove any stale rule of the same name first so re-installs don't pile up
	// duplicates, then add the allow rule for all profiles.
	_ = exec.Command("netsh", "advfirewall", "firewall", "delete", "rule",
		"name="+name).Run()
	err := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
		"name="+name, "dir=in", "action=allow",
		"program="+exePath, "enable=yes", "profile=any").Run()
	if err != nil {
		LogInstall(configPath, "info", "firewall rule skipped (needs admin): "+name)
	} else {
		LogInstall(configPath, "info", "firewall rule added: "+name)
	}
}

// AllowDefender best-effort adds Microsoft Defender exclusions for the agent's
// install folder and process name (Ruki-Q.exe) so
// Defender's real-time / behavior monitoring doesn't quarantine or kill the
// silent background agent. Add-MpPreference requires elevation (Windows does not
// let an unelevated app exclude itself from AV), so this is intentionally
// best-effort: a non-elevated install logs the skip and the agent still runs —
// the exclusion then has to come from an elevated re-run or an org Defender/
// Intune/GPO policy. Exclusions are idempotent, so re-running install is safe.
func AllowDefender(exePath, configPath string) {
	dir := filepath.Dir(exePath)
	dirQ := strings.ReplaceAll(dir, "'", "''")
	// One PowerShell call adds the folder path + both process-name exclusions.
	script := fmt.Sprintf(
		"$ErrorActionPreference='Stop';"+
			"Add-MpPreference -ExclusionPath '%s';"+
			"Add-MpPreference -ExclusionProcess 'Ruki-Q.exe'",
		dirQ,
	)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	if out, err := cmd.CombinedOutput(); err != nil {
		LogInstall(configPath, "info", "defender exclusion skipped (needs admin): "+strings.TrimSpace(string(out)))
		return
	}
	LogInstall(configPath, "info", "defender exclusion added: "+dir)
}

func agentLogUpdatedSince(logPath string, since time.Time) bool {
	fi, err := os.Stat(logPath)
	if err != nil {
		return false
	}
	return fi.ModTime().After(since.Add(-2 * time.Second))
}

// PrintEasyStatus reports process + optional service state.
func PrintEasyStatus() error {
	if err := PrintServiceStatus(); err != nil {
		return err
	}
	running := isAgentProcessRunning()
	if ScheduledTaskExists() {
		fmt.Println("Autostart: Windows Task Scheduler -> Ruki-Q (ONLOGON, background)")
	} else {
		fmt.Println("Autostart: Registry Run key (ONLOGON fallback)")
	}
	if running {
		fmt.Println("Agent process: RUNNING (Ruki-Q.exe)")
		fmt.Println("  Task Manager -> Details -> Ruki-Q.exe")
	} else {
		fmt.Println("Agent process: NOT running")
		fmt.Println("  Run: Ruki-Q.exe -launch-background -config config.yaml")
		fmt.Println("  Debug: Ruki-Q.exe -foreground -config config.yaml")
	}
	if InstallRoot != "" {
		cfgPath := filepath.Join(InstallRoot, "config.yaml")
		if pid, ok := ReadAgentPID(cfgPath); ok {
			fmt.Println("  PID file:", AgentPIDPath(cfgPath), "->", pid)
		}
	}
	dir, _ := ProgramDataLogDir()
	if dir != "" {
		fmt.Println("Logs:", filepath.Join(dir, "agent.log"))
		fmt.Println("Spawn log:", filepath.Join(dir, "spawn.log"))
	}
	return nil
}

func isAgentProcessRunning() bool {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq Ruki-Q.exe", "/NH").Output()
	if err != nil {
		return false
	}
	s := string(out)
	return strings.Contains(s, "Ruki-Q.exe")
}

// ProgramDataLogDir returns the standard log folder path.
func ProgramDataLogDir() (string, error) {
	dir, err := defaultDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "logs"), nil
}

// OpenDashboardURL prints the dashboard URL from config.
func OpenDashboardURL(configPath string) string {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		return ""
	}
	base := strings.TrimSuffix(cfg.Server.BaseURL, "/v1")
	base = strings.TrimSuffix(base, "/")
	return base + "/"
}
