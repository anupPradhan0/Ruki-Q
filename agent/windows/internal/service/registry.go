package service

import (
	"rukiq/agent/internal/apptimeline"
	"rukiq/agent/internal/browser"
	"rukiq/agent/internal/heartbeat"
	"rukiq/agent/internal/systemevents"
	"rukiq/agent/pkg/logger"
)

type collectorSet struct {
	collectors []Collector
	pollers    []Poller
	events     *systemevents.Collector
}

// buildCollectorSet wires enabled modules from feature flags.
func buildCollectorSet(cfg Config, log *logger.Logger, dataDir, deviceID, hostname string) collectorSet {
	var out collectorSet
	add := func(enabled bool, c Collector) {
		if enabled && c != nil {
			out.collectors = append(out.collectors, c)
		}
	}
	addPoll := func(enabled bool, p Poller) {
		if enabled && p != nil {
			out.collectors = append(out.collectors, p)
			out.pollers = append(out.pollers, p)
		}
	}

	add(true, heartbeat.NewCollector(log, deviceID, hostname))

	if cfg.Features.SystemEvents {
		out.events = systemevents.NewCollector(log)
		add(true, out.events)
	}

	addPoll(cfg.Features.App, apptimeline.NewCollector(log))
	addPoll(cfg.Features.Browser, browser.NewCollector(log))

	return out
}
