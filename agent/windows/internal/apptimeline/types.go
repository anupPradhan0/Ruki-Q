package apptimeline

import (
	"time"

	"rukiq/agent/internal/sessionutil"
)

// Report is telemetry module "apptimeline".
type Report struct {
	Sessions    []sessionutil.Session `json:"sessions"`
	CollectedAt time.Time             `json:"collected_at"`
}
