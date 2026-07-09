package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"rukiq/agent/internal/api"
	"rukiq/agent/internal/models"
	"rukiq/agent/internal/systemevents"
	"rukiq/agent/internal/storage"
	"rukiq/agent/pkg/logger"
	"rukiq/agent/pkg/version"
)

// Agent orchestrates collection, persistence, and upload.
type Agent struct {
	cfg                 Config
	log                 *logger.Logger
	collectors          []Collector
	pollers             []Poller
	screenshotCollector Collector
	eventsCollector *systemevents.Collector
	store           *storage.Store
	client              *api.Client
	hostname            string
	agentID             string
}

// NewAgent constructs a ready-to-run agent from configuration.
func NewAgent(cfg Config, log *logger.Logger) (*Agent, error) {
	log = log.WithLevel(cfg.Logging.Level)

	if err := os.MkdirAll(cfg.Agent.DataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	store, err := storage.New(cfg.Agent.DataDir)
	if err != nil {
		return nil, err
	}

	hostname := cfg.Agent.Hostname
	if hostname == "" {
		hostname, _ = os.Hostname()
	}
	if hostname == "" {
		hostname = "unknown-host"
	}

	agentID := cfg.Agent.DeviceID
	if agentID == "" {
		agentID = hostname
	}

	log = log.WithDevice(agentID, hostname)

	set := buildCollectorSet(cfg, log, cfg.Agent.DataDir, agentID, hostname)

	a := &Agent{
		cfg:                 cfg,
		log:                 log,
		collectors:          set.collectors,
		pollers:             set.pollers,
		screenshotCollector: buildScreenshotCollector(cfg, log),
		eventsCollector:     set.events,
		store:               store,
		client:              api.NewClient(cfg.Server),
		hostname:            hostname,
		agentID:             agentID,
	}
	return a, nil
}

// Run starts collection and upload loops until ctx is cancelled.
func (a *Agent) Run(ctx context.Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			msg := fmt.Sprintf("panic in agent.Run: %v", r)
			a.log.Error("panic", "err", r)
			AppendCrashLogDataDir(a.cfg.Agent.DataDir, msg)
			err = fmt.Errorf("%s", msg)
		}
	}()

	_ = writeRunningPID(a.cfg.Agent.DataDir)
	configPath := filepath.Join(filepath.Dir(a.cfg.Agent.DataDir), "config.yaml")
	LogInstall(configPath, "info", fmt.Sprintf("process_started pid=%d ppid=%d collectors=%d data_dir=%s",
		os.Getpid(), os.Getppid(), len(a.collectors), a.cfg.Agent.DataDir))

	// Only start native system-event listening when the legacy /telemetry
	// pipeline is enabled — its drained events are uploaded ONLY by that path
	// (collectAll), which no-ops while legacyTelemetryEnabled is false. Starting
	// it otherwise spins up Windows event hooks whose output is never read.
	if legacyTelemetryEnabled && a.eventsCollector != nil {
		a.eventsCollector.Start(ctx)
	}

	screenshotOn := a.screenshotCollector != nil
	// Report the screenshot state the user actually sees: screenshots are owned
	// by the Ruki-Q pipeline (gated by Features.Screenshot), NOT by the legacy
	// a.screenshotCollector, which is always nil now. Logging screenshotOn here
	// always printed "false" even while screenshots were uploading.
	a.log.Info("agent starting",
		"version", version.String(),
		"pid", os.Getpid(),
		"device_id", a.agentID,
		"hostname", a.hostname,
		"collectors", len(a.collectors),
		"pollers", len(a.pollers),
		"screenshot", a.cfg.Features.Screenshot,
		"collection_interval", a.cfg.Agent.CollectionInterval.String(),
		"upload_interval", a.cfg.Agent.UploadInterval.String(),
		"focus_poll_interval", a.cfg.Agent.FocusPollInterval.String(),
		"data_dir", a.cfg.Agent.DataDir,
	)

	go a.focusPollLoop(ctx)

	collectTicker := time.NewTicker(a.cfg.Agent.CollectionInterval)
	uploadTicker := time.NewTicker(a.cfg.Agent.UploadInterval)
	defer collectTicker.Stop()
	defer uploadTicker.Stop()

	var screenshotTicker *time.Ticker
	var screenshotC <-chan time.Time
	if screenshotOn {
		screenshotTicker = time.NewTicker(a.cfg.Agent.ScreenshotInterval)
		defer screenshotTicker.Stop()
		screenshotC = screenshotTicker.C
		go func() {
			select {
			case <-ctx.Done():
				return
			case <-time.After(45 * time.Second):
				a.collectScreenshot(ctx)
			}
		}()
	}

	a.collectAll(ctx)
	a.uploadAfterCollect(ctx)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-collectTicker.C:
			a.collectAll(ctx)
			a.uploadAfterCollect(ctx)
		case <-screenshotC:
			a.collectScreenshot(ctx)
			a.uploadAfterCollect(ctx)
		case <-uploadTicker.C:
			a.uploadAfterCollect(ctx)
		}
	}
}

// legacyTelemetryEnabled gates the old /telemetry collect+upload pipeline. It is
// OFF: the Ruki-Q pipeline (internal/rukiq) now owns activity, browser URLs, and
// screenshots, and the Ruki-Q server has no /telemetry endpoint — so the legacy
// path only produced 404 spam and grew the offline queue.json unbounded.
const legacyTelemetryEnabled = false

func (a *Agent) focusPollLoop(ctx context.Context) {
	if !legacyTelemetryEnabled {
		return
	}
	if len(a.pollers) == 0 {
		return
	}
	t := time.NewTicker(a.cfg.Agent.FocusPollInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			for _, p := range a.pollers {
				p.Poll(ctx)
			}
		}
	}
}

func (a *Agent) uploadAfterCollect(ctx context.Context) {
	if !legacyTelemetryEnabled {
		return
	}
	if err := a.flush(ctx); err != nil {
		a.log.Error("upload flush", "err", err)
	}
}

func (a *Agent) collectScreenshot(ctx context.Context) {
	if a.screenshotCollector == nil {
		return
	}
	a.log.Debug("screenshot capture")
	a.collectOne(ctx, a.screenshotCollector)
}

func (a *Agent) collectAll(ctx context.Context) {
	if !legacyTelemetryEnabled {
		return
	}
	var wg sync.WaitGroup
	for _, c := range a.collectors {
		wg.Add(1)
		go func(col Collector) {
			defer wg.Done()
			a.collectOne(ctx, col)
		}(c)
	}
	wg.Wait()
}

func (a *Agent) collectOne(ctx context.Context, col Collector) {
	ctx, cancel := context.WithTimeout(ctx, a.cfg.Server.Timeout)
	defer cancel()

	data, err := col.Collect(ctx)
	if err != nil {
		a.log.Error("collect failed", "module", col.Name(), "err", err)
		return
	}
	if len(data) == 0 || string(data) == "null" {
		return
	}
	if skipEmptyReport(data) {
		return
	}

	payload := models.Payload{
		AgentID:     a.agentID,
		Hostname:    a.hostname,
		CollectedAt: time.Now().UTC(),
		Module:      col.Name(),
		Data:        data,
	}

	if err := a.store.Enqueue(payload); err != nil {
		a.log.Error("persist payload", "module", col.Name(), "err", err)
	}
}

func skipEmptyReport(data json.RawMessage) bool {
	var m map[string]json.RawMessage
	if json.Unmarshal(data, &m) != nil {
		return false
	}
	for _, key := range []string{"sessions", "events", "segments"} {
		if raw, ok := m[key]; ok {
			if string(raw) == "[]" || string(raw) == "null" {
				return true
			}
		}
	}
	return false
}

func (a *Agent) flush(ctx context.Context) error {
	batch, err := a.store.DequeueAll()
	if err != nil {
		return err
	}
	if len(batch) == 0 {
		return nil
	}

	raw, err := json.Marshal(batch)
	if err != nil {
		return err
	}

	if err := a.client.Upload(ctx, raw); err != nil {
		_ = a.store.Requeue(batch)
		a.log.Error("upload failed", "err", err, "count", len(batch), "modules", moduleNames(batch), "url", a.cfg.Server.BaseURL+"/telemetry")
		return err
	}

	a.log.Info("uploaded batch", "count", len(batch), "modules", moduleNames(batch), "url", a.cfg.Server.BaseURL+"/telemetry")
	return nil
}

func moduleNames(batch []models.Payload) []string {
	seen := make(map[string]struct{})
	var names []string
	for _, p := range batch {
		if _, ok := seen[p.Module]; ok {
			continue
		}
		seen[p.Module] = struct{}{}
		names = append(names, p.Module)
	}
	return names
}
