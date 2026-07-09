// Package rukiq wires the Ruki-Q activity pipeline for the Windows agent:
// enrollment -> session lifecycle -> focus-segment reporting. It reuses the
// existing Win32 capture (pkg/winutil) and speaks the same server protocol as
// the Linux ems-agent (POST /api/v1/ingest/segments, x-device-token auth).
//
// It is self-contained and intended to run alongside the legacy telemetry
// collectors; it owns its own enrollment/credentials and HTTP client.
package rukiq

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"rukiq/agent/internal/rukiq/agentconfig"
	"rukiq/agent/internal/rukiq/client"
	"rukiq/agent/internal/rukiq/enroll"
	"rukiq/agent/internal/rukiq/focus"
	"rukiq/agent/internal/rukiq/idle"
	"rukiq/agent/internal/rukiq/reporter"
	"rukiq/agent/internal/rukiq/screenshot"
	"rukiq/agent/internal/rukiq/session"
)

// Options controls which Ruki-Q collectors run.
type Options struct {
	// Screenshots enables periodic screenshot capture + upload.
	Screenshots bool
}

const (
	// idleThreshold matches the Linux agent: no input for 2.5 min -> idle.
	idleThreshold = 150 * time.Second
	// reportFlushInterval is how often accumulated segments are sent.
	reportFlushInterval = 60 * time.Second
	// shutdownFlushTimeout bounds the final flush so shutdown stays bounded.
	shutdownFlushTimeout = 5 * time.Second
)

// Enroll performs (or reuses) device enrollment and returns the credentials.
// Used by the `enroll` subcommand the installer runs before starting the agent.
func Enroll(ctx context.Context) (*agentconfig.Config, error) {
	return enroll.EnsureEnrolled(ctx)
}

// recoverLog turns a panic in a background goroutine into a logged line instead
// of a silent process-wide crash. A panic in ANY goroutine normally kills the
// whole agent (and in background mode the panic text is lost to a missing
// console), so every long-lived rukiq goroutine defers this.
func recoverLog(what string) {
	if r := recover(); r != nil {
		log.Printf("[rukiq] PANIC in %s (recovered): %v", what, r)
	}
}

// Run starts the Ruki-Q activity pipeline and blocks until ctx is cancelled.
//
// If the device is not enrolled and no enrollment token is present, it logs a
// hint and returns nil — a soft skip so it never crashes the host agent.
func Run(ctx context.Context, opts Options) (err error) {
	// A panic here (or in the goroutines below) must not take down the host
	// agent process — log it and return instead.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[rukiq] PANIC (recovered): %v", r)
			err = fmt.Errorf("rukiq panic: %v", r)
		}
	}()

	cfg, e := enroll.EnsureEnrolled(ctx)
	err = e
	if err != nil {
		if errors.Is(err, enroll.ErrNotEnrolled) {
			log.Printf("[rukiq] not enrolled — skipping activity pipeline (set %s to enroll)", enroll.EnvToken)
			return nil
		}
		return err
	}
	log.Printf("[rukiq] device %s ready (server %s)", cfg.DeviceID, cfg.APIBase)

	api := client.New(cfg.APIBase)

	// Open a monitoring session (best-effort, retried in the background so a slow
	// or unreachable server doesn't delay tracking; the reporter buffers until a
	// session id is available).
	sessionMgr := session.New(api, cfg.DeviceToken)
	go func() {
		defer recoverLog("session.Start")
		sessionMgr.Start(ctx)
	}()

	// Shared idle signal: drives both the active/idle split and screenshot skip.
	idleProvider := idle.New(idleThreshold)

	rep := reporter.New(
		api, cfg.DeviceToken,
		focus.New(),
		idleProvider,
		sessionMgr,
		reportFlushInterval,
	)

	done := make(chan struct{})
	go func() {
		defer close(done) // runs after recoverLog, so shutdown never hangs on a panic
		defer recoverLog("reporter")
		rep.Run(ctx)
	}()

	// Screenshots upload independently of the session (the server's upload-url
	// flow needs only the device token), skipping captures while idle/away.
	if opts.Screenshots {
		shots := screenshot.New(api, cfg.DeviceToken, idleProvider)
		go func() {
			defer recoverLog("screenshot")
			shots.Run(ctx)
		}()
		log.Printf("[rukiq] screenshot capture enabled")
	}

	log.Printf("[rukiq] activity pipeline running")
	<-ctx.Done()
	<-done // let the reporter's Run loop exit before the final flush

	// Drain the reporter, then close the session. Both are bounded.
	flushCtx, cancel := context.WithTimeout(context.Background(), shutdownFlushTimeout)
	rep.Flush(flushCtx)
	cancel()
	sessionMgr.End()

	log.Printf("[rukiq] activity pipeline stopped")
	return nil
}
