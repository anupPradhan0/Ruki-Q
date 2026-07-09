//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"rukiq/agent/internal/service"
	"rukiq/agent/pkg/logger"
	"rukiq/agent/pkg/version"
)

func handleWindowsCLI(install, installService, uninstall, status, launchBackground, registerLogonTask, diagnose bool, configPath string, log *logger.Logger) (exit bool, err error) {
	if diagnose {
		resolved, e := service.ResolveConfigPath(configPath)
		if e != nil {
			return true, e
		}
		return true, service.PrintDiagnose(resolved)
	}

	if registerLogonTask {
		resolved, e := service.ResolveConfigPath(configPath)
		if e != nil {
			return true, e
		}
		exe, e := os.Executable()
		if e != nil {
			return true, e
		}
		exe, e = filepath.Abs(exe)
		if e != nil {
			return true, e
		}
		_ = service.RemoveStartupRun()
		_ = service.RemoveScheduledTask()
		if e := service.RegisterLogonAutostart(exe, resolved); e != nil {
			return true, e
		}
		fmt.Println("Logon autostart registered (hidden, no extra console).")
		return true, nil
	}

	if launchBackground {
		resolved, e := service.ResolveConfigPath(configPath)
		if e != nil {
			return true, e
		}
		exe, e := os.Executable()
		if e != nil {
			return true, e
		}
		exe, e = filepath.Abs(exe)
		if e != nil {
			return true, e
		}
		pid, e := service.LaunchBackground(exe, resolved)
		if e != nil {
			return true, e
		}
		if pid > 0 {
			fmt.Printf("Agent started in background (detached), pid=%d\n", pid)
		} else {
			fmt.Println("Agent started in background (detached).")
		}
		return true, nil
	}

	if status {
		if e := service.PrintEasyStatus(); e != nil {
			return true, e
		}
		if root := service.InstallRoot; root != "" {
			fmt.Println("  Bootstrap log:", filepath.Join(root, "data", "logs", "bootstrap.log"))
		}
		return true, nil
	}

	resolved, err := service.ResolveConfigPath(configPath)
	if err != nil {
		service.AppendBootstrapLog("resolve config: " + err.Error())
		return true, err
	}

	if uninstall {
		_ = service.RemoveStartupRun()
		_ = service.RemoveScheduledTask()
		if e := service.UninstallService(); e != nil {
			return true, e
		}
		fmt.Println("Agent removed (service + startup).")
		return true, nil
	}

	if install || installService {
		exe, e := os.Executable()
		if e != nil {
			return true, e
		}
		exe, e = filepath.Abs(exe)
		if e != nil {
			return true, e
		}

		if installService {
			progConfig, e := service.InstallConfigCopy(resolved)
			if e != nil {
				service.AppendBootstrapLog("install config copy: " + e.Error())
				return true, fmt.Errorf("install config: %w", e)
			}
			if e := service.InstallAndStartService(exe, progConfig); e != nil {
				service.AppendBootstrapLog("service install: " + e.Error())
				return true, e
			}
			fmt.Println("Windows SERVICE installed:", service.ServiceDisplayName())
			fmt.Println("  config:", progConfig)
			fmt.Println("  logs:  C:\\ProgramData\\Ruki-Q\\data\\logs\\agent.log")
			fmt.Println("  note: for screenshots/activity, prefer: Ruki-Q.exe -install")
			return true, nil
		}

		// Default: easy install — user session, Task Manager, full data collection.
		if e := service.InstallEasy(exe, resolved); e != nil {
			service.AppendBootstrapLog("install easy: " + e.Error())
			return true, fmt.Errorf("install failed: %w", e)
		}
		progConfig := filepath.Join(service.InstallRoot, "config.yaml")
		dash := service.OpenDashboardURL(progConfig)
		fmt.Println("")
		if service.InstallWarning != "" {
			fmt.Println("  WARNING:", service.InstallWarning)
			fmt.Println("  Agent is installed; data will upload when the server is online.")
			fmt.Println("")
		}
		fmt.Println("=== Ruki-Q installed ===")
		fmt.Println("  Build:", version.String())
		fmt.Println("  Agent is RUNNING in background (verified)")
		if root := service.InstallRoot; root != "" {
			fmt.Println("  Installed to:", root+"\\Ruki-Q.exe")
		}
		fmt.Println("  Autostart: ON (Windows Task Scheduler, every logon)")
		fmt.Println("  Task Manager -> Details -> Ruki-Q.exe")
		fmt.Println("  Data uploads automatically (every ~60 seconds)")
		if root := service.InstallRoot; root != "" {
			fmt.Println("  Logs:", filepath.Join(root, "data", "logs", "agent.log"))
		}
		if dash != "" {
			fmt.Println("  View data:", dash)
		}
		fmt.Println("")
		fmt.Println("  Check status: Ruki-Q.exe -status")
		return true, nil
	}

	isSvc, e := service.RunningAsService()
	if e != nil {
		return false, e
	}
	if !isSvc {
		return false, nil
	}

	cfg, e := service.LoadConfig(resolved)
	if e != nil {
		service.AppendBootstrapLog("service load config: " + e.Error())
		return true, e
	}
	agentLog, logPath, e := service.SetupAgentLogger(cfg, true)
	if e != nil {
		service.AppendBootstrapLog("service log setup: " + e.Error())
		return true, e
	}
	agentLog.Info("service starting", "log_file", logPath, "config", resolved)

	agent, e := service.NewAgent(cfg, agentLog)
	if e != nil {
		service.AppendBootstrapLog("service new agent: " + e.Error())
		return true, e
	}
	if e := service.RunAsService(service.ServiceName(), service.NewAgentHandler(agent, agentLog)); e != nil {
		service.AppendBootstrapLog("service run: " + e.Error())
		return true, e
	}
	return true, nil
}
