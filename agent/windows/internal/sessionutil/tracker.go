package sessionutil

import (
	"sync"
	"time"
)

// Session is an open/closed focus interval.
type Session struct {
	Key              FocusKey `json:"-"`
	OpenedAt         time.Time `json:"opened_at"`
	ClosedAt         time.Time `json:"closed_at,omitempty"`
	DurationSeconds  float64   `json:"duration_seconds"`
	PID              uint32    `json:"pid"`
	ProcessName      string    `json:"process_name"`
	ExecutablePath   string    `json:"executable_path,omitempty"`
	WindowTitle      string    `json:"window_title"`
	HWND             uintptr   `json:"hwnd,omitempty"`
	DocumentPath     string    `json:"document_path,omitempty"`
	URL              string    `json:"url,omitempty"`
	InnerTitle       string    `json:"inner_title,omitempty"`
}

// Tracker maintains the active session and emits closed sessions.
type Tracker struct {
	mu      sync.Mutex
	active  *Session
	closed  []Session
}

// NewTracker creates a session tracker.
func NewTracker() *Tracker {
	return &Tracker{}
}

// Update switches sessions when focus changes.
func (t *Tracker) Update(now time.Time, key FocusKey, meta func(*Session)) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.active != nil && t.active.Key.String() == key.String() {
		return
	}
	if t.active != nil {
		t.closeLocked(now)
	}
	s := &Session{
		Key:      key,
		OpenedAt: now.UTC(),
	}
	if meta != nil {
		meta(s)
	}
	t.active = s
}

// CloseActive ends the current session if any.
func (t *Tracker) CloseActive(now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.active != nil {
		t.closeLocked(now)
	}
}

func (t *Tracker) closeLocked(now time.Time) {
	end := now.UTC()
	t.active.ClosedAt = end
	d := end.Sub(t.active.OpenedAt).Seconds()
	if d < 0 {
		d = 0
	}
	t.active.DurationSeconds = d
	t.closed = append(t.closed, *t.active)
	t.active = nil
}

// DrainClosed returns and clears closed sessions.
func (t *Tracker) DrainClosed() []Session {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := t.closed
	t.closed = nil
	return out
}

// Active returns a copy of the open session if any.
func (t *Tracker) Active() *Session {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.active == nil {
		return nil
	}
	cp := *t.active
	return &cp
}
