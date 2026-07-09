//go:build windows

package service

import (
	"fmt"
	"os/exec"
	"strings"
)

const scheduledTaskName = "Ruki-Q"

// RegisterLogonAutostart registers hidden autostart at user logon using BOTH a
// Task Scheduler task AND the HKCU Run key — not one-or-the-other.
//
// Why both (the Fast Startup bug): the scheduled task's -AtLogOn trigger does
// NOT reliably fire after a Windows "Fast Startup" (hiberboot) shutdown — the
// daily 6 PM power-off most offices do. On the next morning's power-on the task
// stays at "has not yet run" and the agent never restarts. The HKCU Run key is
// processed by userinit/Explorer on every interactive logon, including a
// hybrid-boot resume, so it covers exactly the case the task misses. The Run key
// also has no execution-policy/GPO dependency. A single-instance mutex
// (AcquireSingleInstance) keeps the two launchers from double-starting the agent.
//
// Succeeds if at least one mechanism registered; only errors if BOTH fail.
func RegisterLogonAutostart(exePath, configPath string) error {
	taskErr := InstallScheduledTask(exePath, configPath)
	runErr := InstallStartupRun(exePath, configPath)

	if taskErr != nil && runErr != nil {
		return fmt.Errorf("autostart task: %w; registry run: %v", taskErr, runErr)
	}
	if taskErr != nil {
		LogInstall(configPath, "warn", "scheduled task registration failed; Run-key autostart still active: "+taskErr.Error())
	}
	if runErr != nil {
		LogInstall(configPath, "warn", "Run-key registration failed; scheduled task autostart still active: "+runErr.Error())
	}
	return nil
}

// InstallScheduledTask registers the agent to start automatically at user logon.
//
// It is built with PowerShell's Register-ScheduledTask (not bare `schtasks
// /Create … /SC ONLOGON`) for two reasons learned the hard way:
//
//  1. The bare CLI form leaves Windows' DEFAULT power conditions enabled
//     (DisallowStartIfOnBatteries + StopIfGoingOnBatteries), so on a laptop on
//     battery the logon task silently never starts. We disable both here.
//  2. The task ACTION runs the agent EXE DIRECTLY (with -background, which hides
//     its own console). The previous design launched the agent through a hidden
//     PowerShell script, which a locked-down machine's execution policy / GPO can
//     block — so nothing started at boot on managed machines. Running the exe
//     directly removes any PowerShell dependency from the autostart path.
//
// Register-ScheduledTask is a cmdlet (not a script file), so it isn't subject to
// the script execution policy, and it builds correctly-ordered task XML for us.
func InstallScheduledTask(exePath, configPath string) error {
	exePath, err := AbsPath(exePath)
	if err != nil {
		return err
	}
	configPath, err = AbsPath(configPath)
	if err != nil {
		return err
	}

	_ = RemoveScheduledTask()

	// Single-quote escaping for the PowerShell string literals below.
	exeQ := strings.ReplaceAll(exePath, "'", "''")
	cfgQ := strings.ReplaceAll(configPath, "'", "''")

	script := strings.Join([]string{
		"$ErrorActionPreference='Stop';",
		fmt.Sprintf("$a=New-ScheduledTaskAction -Execute '%s' -Argument '-background -config \"%s\"';", exeQ, cfgQ),
		"$t=New-ScheduledTaskTrigger -AtLogOn -User \"$env:USERNAME\";",
		"$s=New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -MultipleInstances IgnoreNew;",
		"$p=New-ScheduledTaskPrincipal -UserId \"$env:USERNAME\" -LogonType Interactive -RunLevel Limited;",
		fmt.Sprintf("Register-ScheduledTask -TaskName '%s' -Action $a -Trigger $t -Settings $s -Principal $p -Force | Out-Null", scheduledTaskName),
	}, "")

	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("register-scheduledtask: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// RemoveLegacyAutostart (which purges every pre-rebrand agent) lives in
// legacy_cleanup_windows.go.

// ScheduledTaskExists reports whether the Ruki-Q task is registered.
func ScheduledTaskExists() bool {
	cmd := exec.Command("schtasks", "/Query", "/TN", scheduledTaskName)
	return cmd.Run() == nil
}

// RemoveScheduledTask deletes the logon scheduled task.
func RemoveScheduledTask() error {
	cmd := exec.Command("schtasks", "/Delete", "/TN", scheduledTaskName, "/F")
	out, err := cmd.CombinedOutput()
	if err != nil {
		s := strings.TrimSpace(string(out))
		if strings.Contains(s, "cannot find") || strings.Contains(s, "does not exist") {
			return nil
		}
		return fmt.Errorf("schtasks delete: %w (%s)", err, s)
	}
	return nil
}
