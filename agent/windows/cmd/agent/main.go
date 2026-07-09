// Command agent is the Windows monitoring agent entrypoint.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	stdlog "log"
	"os"
	"os/signal"
	"syscall"

	"rukiq/agent/internal/rukiq"
	"rukiq/agent/internal/service"
	"rukiq/agent/pkg/logger"
)

func main() {
	configPath := flag.String("config", "", "path to YAML config (default: configs/config.yaml beside executable)")
	install := flag.Bool("install", false, "install and run in background (easy mode, no Admin needed)")
	installService := flag.Bool("install-service", false, "install as Windows Service (Admin, optional)")
	uninstall := flag.Bool("uninstall-service", false, "remove Windows service and startup entry")
	status := flag.Bool("status", false, "show Windows service install state (Windows only)")
	background := flag.Bool("background", false, "hide console window (used with startup run)")
	foreground := flag.Bool("foreground", false, "keep console visible for debugging (Windows)")
	launchBackground := flag.Bool("launch-background", false, "start agent detached from console and exit (Windows)")
	registerLogonTask := flag.Bool("register-logon-task", false, "register hidden autostart at user logon (Windows)")
	diagnose := flag.Bool("diagnose", false, "print all log files and status (Windows)")
	flag.Parse()

	if (*background || *launchBackground) && !*foreground {
		hideConsoleWindow()
	}

	log := logger.New(os.Stdout)

	// `agent enroll` enrolls with the Ruki-Q server and exits — the installer runs
	// this to obtain device credentials before starting the long-running agent.
	if flag.Arg(0) == "enroll" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		cfg, err := rukiq.Enroll(ctx)
		if err != nil {
			log.Error("enroll", "err", err)
			os.Exit(1)
		}
		log.Info("enrolled", "device", cfg.DeviceID, "server", cfg.APIBase)
		return
	}

	doInstall := *install || *installService
	if exit, err := handleWindowsCLI(doInstall, *installService, *uninstall, *status, *launchBackground, *registerLogonTask, *diagnose, *configPath, log); exit {
		if err != nil {
			log.Error("cli", "err", err)
			os.Exit(1)
		}
		return
	}

	resolved, err := service.ResolveConfigPath(*configPath)
	if err != nil {
		log.Error("resolve config", "err", err)
		service.LogCrash(resolved, "resolve config: "+err.Error())
		os.Exit(1)
	}

	cfg, err := service.LoadConfig(resolved)
	if err != nil {
		log.Error("load config", "err", err)
		service.LogCrash(resolved, "load config: "+err.Error())
		os.Exit(1)
	}

	serviceMode := isWindowsService()
	// In background mode the console has been detached (FreeConsole), so
	// suppress stdout from the logger — writes to the old console handle would
	// silently fail and only the log file matters.
	suppressConsole := serviceMode || (*background && !*foreground)
	log, logPath, err := service.SetupAgentLogger(cfg, suppressConsole)
	if err != nil {
		fmt.Fprintf(os.Stderr, "log setup: %v\n", err)
		service.LogCrash(resolved, "log setup: "+err.Error())
		os.Exit(1)
	}
	log.Info("logging enabled", "file", logPath, "service_mode", serviceMode, "config", resolved)

	// The Ruki-Q pipeline subpackages log via the standard library logger. Route
	// it into agent.log always; also echo to stdout for `-foreground` debug runs.
	if f, ferr := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); ferr == nil {
		if suppressConsole {
			stdlog.SetOutput(f)
		} else {
			stdlog.SetOutput(io.MultiWriter(f, os.Stdout))
		}
	}

	// Single-instance guard: autostart registers BOTH a scheduled task and an
	// HKCU Run-key entry (so the agent survives Fast Startup, which defeats the
	// task's logon trigger). Both can fire at one logon — this makes the second
	// launch exit instead of running a duplicate agent. Fails open on any error.
	release, sole := service.AcquireSingleInstance()
	if !sole {
		log.Info("another Ruki-Q agent is already running — exiting this instance")
		return
	}
	defer release()

	agent, err := service.NewAgent(cfg, log)
	if err != nil {
		log.Error("init agent", "err", err)
		service.LogCrash(resolved, "init agent: "+err.Error())
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Ruki-Q activity pipeline (enroll -> session -> focus segments). Runs
	// alongside the legacy collectors and owns its own credentials; a missing
	// enrollment is a soft skip so it never takes down the host agent.
	go func() {
		if err := rukiq.Run(ctx, rukiq.Options{Screenshots: cfg.Features.Screenshot}); err != nil && ctx.Err() == nil {
			log.Error("rukiq pipeline stopped", "err", err)
		}
	}()

	if err := agent.Run(ctx); err != nil && ctx.Err() == nil {
		log.Error("agent stopped", "err", err)
		service.LogCrash(resolved, "agent run: "+err.Error())
		os.Exit(1)
	}

	log.Info("agent stopped")
}
