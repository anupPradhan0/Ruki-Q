package service

import "rukiq/agent/pkg/logger"

// buildScreenshotCollector previously created the GDI screenshot collector that
// uploaded via the legacy /telemetry path. Screenshots are now captured and
// uploaded by the Ruki-Q pipeline (internal/rukiq/screenshot) using the server's
// presigned-URL flow, so this legacy path is disabled to avoid double-capture.
//
// The features.screenshot toggle is still honoured — it now gates the Ruki-Q
// screenshot loop instead (see cmd/agent: rukiq.Options{Screenshots: ...}).
func buildScreenshotCollector(cfg Config, log *logger.Logger) Collector {
	_ = cfg
	_ = log
	return nil
}
