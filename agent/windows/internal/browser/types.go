package browser

import (
	"time"

	"rukiq/agent/internal/sessionutil"
)

// TabSession is a browser tab focus interval.
type TabSession struct {
	Browser         string    `json:"browser"`
	URL             string    `json:"url,omitempty"`
	Title           string    `json:"title"`
	StartedAt       time.Time `json:"started_at"`
	EndedAt         time.Time `json:"ended_at,omitempty"`
	DurationSeconds float64   `json:"duration_seconds"`
	Incognito       bool      `json:"incognito,omitempty"`
}

// Report is telemetry module "browser".
type Report struct {
	Sessions    []TabSession `json:"sessions"`
	CollectedAt time.Time    `json:"collected_at"`
}

// fromSession converts a generic session to TabSession.
func fromSession(s sessionutil.Session, browser string) TabSession {
	return TabSession{
		Browser:         browser,
		URL:             s.URL,
		Title:           s.WindowTitle,
		StartedAt:       s.OpenedAt,
		EndedAt:         s.ClosedAt,
		DurationSeconds: s.DurationSeconds,
	}
}
