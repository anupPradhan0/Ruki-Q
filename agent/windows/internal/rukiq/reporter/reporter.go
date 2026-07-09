// Package reporter samples (focused app + window title + idle state) on a fixed
// tick and turns the stream into FOCUS SEGMENTS: one segment per continuous
// stretch of focus on a single (app, title), or per idle stretch. Each segment
// carries precise start/end timestamps, so the dashboard can render a
// minute-by-minute timeline of *what* the user did — not just an aggregate.
//
// A segment closes (and a new one opens) whenever the focused window's app or
// title changes, or the idle state flips. Closed segments are batched and
// flushed to the server (POST /api/v1/ingest/segments). A long-lived segment is
// chunked at the flush interval so we never hold a huge/forever segment. A
// failed send is merged back, preserving order, and retried on the next flush.
//
// Suspend/resume handling: the system clock advances while the machine is
// asleep but the process is frozen. On resume, the first sample/flush detects a
// gap larger than suspendThreshold, closes the segment at the last real
// interaction time, and injects an idle segment for the entire gap.
//
// This mirrors the Linux agent's reporter so both platforms produce identical
// segment data for the same dashboard pipeline.
package reporter

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"rukiq/agent/internal/rukiq/client"
	"rukiq/agent/internal/rukiq/focus"
)

const (
	// sampleInterval is how often we sample app+title+idle.
	sampleInterval = 5 * time.Second
	// maxSegment caps how long a single focus segment may grow before it is
	// force-closed at a flush. Bounds row size, limits crash data loss, and keeps
	// a user parked on ONE window showing as active within a couple of minutes.
	maxSegment = 2 * time.Minute
	// maxTitleLen truncates very long window titles before sending.
	maxTitleLen = 512
	// maxBatchSegments bounds how many segments go in one flush. The server
	// rejects requests with more than this, so an offline backlog must be sent in
	// chunks — otherwise it would 400 forever and never drain.
	maxBatchSegments = 500
	// suspendThreshold: a gap between samples larger than this means the system
	// slept. 30s is 6× the normal interval — sensitive enough to catch a quick
	// sleep, conservative enough to avoid false positives on a slow flush.
	suspendThreshold = 30 * time.Second

	stateActive = "active"
	stateIdle   = "idle"
	// idleApp / noWindowApp are synthetic app labels for non-app time.
	idleApp     = "idle"
	noWindowApp = "idle-desktop"
)

// AppProvider yields the currently focused window (app + title).
type AppProvider interface{ Current() focus.Info }

// IdleProvider reports whether the user is currently idle.
type IdleProvider interface{ IsIdle() bool }

// SessionProvider yields the current session id (empty if none is open).
type SessionProvider interface{ SessionID() string }

// segment is a single in-progress focus stretch (kept open until its identity
// changes or it is chunked/closed at a flush).
type segment struct {
	app     string
	title   string
	url     string
	state   string
	started time.Time
}

// Reporter turns sampled focus state into segments and flushes them.
type Reporter struct {
	client        *client.Client
	deviceToken   string
	apps          AppProvider
	idle          IdleProvider
	sessions      SessionProvider
	flushInterval time.Duration

	mu           sync.Mutex
	pending      []client.Segment // closed segments awaiting flush (chronological)
	cur          *segment         // currently open segment (nil until first sample)
	lastSampleAt time.Time        // last time we were alive (zero until first sample)

	// Last real focused window seen while active. Used to "carry forward" the app
	// across momentary blank reads from the window backend (GetForegroundWindow
	// can briefly return nothing during desktop focus / app switching). Only
	// touched in sample(), which runs on a single goroutine, so it needs no lock.
	lastApp   string
	lastTitle string
	lastURL   string
}

// New builds a reporter for an enrolled device.
func New(c *client.Client, deviceToken string, apps AppProvider, idle IdleProvider, sessions SessionProvider, flushInterval time.Duration) *Reporter {
	return &Reporter{
		client:        c,
		deviceToken:   deviceToken,
		apps:          apps,
		idle:          idle,
		sessions:      sessions,
		flushInterval: flushInterval,
	}
}

// Run samples on a fast tick and flushes on the flush interval until ctx ends.
func (r *Reporter) Run(ctx context.Context) {
	sampleT := time.NewTicker(sampleInterval)
	defer sampleT.Stop()
	flushT := time.NewTicker(r.flushInterval)
	defer flushT.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-sampleT.C:
			r.sample()
		case <-flushT.C:
			r.flush(ctx)
		}
	}
}

// injectSuspendGapLocked detects a sleep/suspend gap and injects an idle segment
// for the missing time. It sets lastSampleAt = now so whichever of sample() or
// flush() runs first handles it and the other skips it. Caller must hold r.mu.
func (r *Reporter) injectSuspendGapLocked(now time.Time) {
	if r.lastSampleAt.IsZero() || now.Sub(r.lastSampleAt) <= suspendThreshold {
		return
	}
	gap := now.Sub(r.lastSampleAt)
	// Close the open segment at the last real interaction time (not now, since
	// the user wasn't active during the gap).
	if r.cur != nil {
		r.closeLocked(r.lastSampleAt)
	}
	durSec := int(gap / time.Second)
	if durSec > 0 {
		r.pending = append(r.pending, client.Segment{
			App:         idleApp,
			Title:       "",
			State:       stateIdle,
			StartedAt:   r.lastSampleAt.UTC().Format(time.RFC3339),
			EndedAt:     now.UTC().Format(time.RFC3339),
			DurationSec: durSec,
		})
	}
	log.Printf("[report] suspend/sleep detected: %.0f min idle injected", gap.Minutes())
	r.lastSampleAt = now
}

// sample observes the focused window + idle state and extends or rolls the
// current segment.
func (r *Reporter) sample() {
	info := r.apps.Current()
	app, title, url, state := info.App, truncateTitle(info.Title), info.URL, stateActive
	// A screensaver / lock screen means the user is away — count as idle even if
	// the idle timer hasn't fired.
	if r.idle.IsIdle() || isAwayApp(info.App) {
		app, title, url, state = idleApp, "", "", stateIdle
	} else if app == "" {
		// The window backend returned no focused window, but the user IS active
		// (input within the idle threshold). Rather than emit "idle-desktop" — which
		// reads like the user did nothing — carry forward the last real app we saw.
		// Fall back to idle-desktop only if we have never seen a real window yet.
		if r.lastApp != "" {
			app, title, url = r.lastApp, r.lastTitle, r.lastURL
		} else {
			app, title, url = noWindowApp, "", ""
		}
	} else {
		// Real focused window while active — remember it for carry-forward.
		r.lastApp, r.lastTitle, r.lastURL = app, title, url
	}
	now := time.Now()

	r.mu.Lock()
	defer r.mu.Unlock()

	r.injectSuspendGapLocked(now) // handle sleep gap before any segment logic
	r.lastSampleAt = now          // mark alive for next suspend check

	if r.cur == nil {
		r.cur = &segment{app: app, title: title, url: url, state: state, started: now}
		return
	}
	// A URL change (same browser app + title) opens a new segment too, so each
	// page visited is its own timeline row.
	if r.cur.app == app && r.cur.title == title && r.cur.url == url && r.cur.state == state {
		return // same segment continues
	}
	r.closeLocked(now)
	r.cur = &segment{app: app, title: title, url: url, state: state, started: now}
}

// closeLocked appends the open segment (started..end) to pending and clears it.
// Sub-second segments are dropped. Caller must hold r.mu.
func (r *Reporter) closeLocked(end time.Time) {
	if r.cur == nil {
		return
	}
	dur := int(end.Sub(r.cur.started) / time.Second)
	if dur > 0 {
		r.pending = append(r.pending, client.Segment{
			App:         r.cur.app,
			Title:       r.cur.title,
			URL:         r.cur.url,
			State:       r.cur.state,
			StartedAt:   r.cur.started.UTC().Format(time.RFC3339),
			EndedAt:     end.UTC().Format(time.RFC3339),
			DurationSec: dur,
		})
	}
	r.cur = nil
}

// Flush closes the open segment and sends everything (used on shutdown).
func (r *Reporter) Flush(ctx context.Context) {
	r.mu.Lock()
	r.closeLocked(time.Now())
	r.mu.Unlock()
	r.flush(ctx)
}

// flush sends accumulated segments. It checks for a suspend gap first (in case
// the flush ticker fires before the sample ticker after a resume), then chunks
// any over-long open segment, then ships the pending batch.
func (r *Reporter) flush(ctx context.Context) {
	sessionID := r.sessions.SessionID()
	if sessionID == "" {
		return // no session yet — keep accumulating
	}

	now := time.Now()
	r.mu.Lock()

	// Suspend check: flush might fire before sample after a resume. Handle the
	// gap here so the open segment isn't wrongly closed with endedAt = resume time.
	r.injectSuspendGapLocked(now)

	// Normal max-segment chunking (only runs if no suspend gap was just injected,
	// since injectSuspendGapLocked sets r.cur = nil when it closes a segment).
	if r.cur != nil && now.Sub(r.cur.started) >= maxSegment {
		id := *r.cur
		r.closeLocked(now)
		r.cur = &segment{app: id.app, title: id.title, url: id.url, state: id.state, started: now}
	}
	if len(r.pending) == 0 {
		r.mu.Unlock()
		return
	}
	// Send at most maxBatchSegments per flush; leftovers drain on later flushes.
	var batch []client.Segment
	if len(r.pending) > maxBatchSegments {
		// Cap the slice (3-index) so mergeBack's append can't clobber the remainder.
		batch = r.pending[:maxBatchSegments:maxBatchSegments]
		r.pending = r.pending[maxBatchSegments:]
	} else {
		batch = r.pending
		r.pending = nil
	}
	r.mu.Unlock()

	report := client.SegmentReport{SessionID: sessionID, Segments: batch}
	if err := r.client.IngestSegments(ctx, r.deviceToken, report); err != nil {
		log.Printf("[report] send failed, will retry: %v", err)
		r.mergeBack(batch)
	}
}

// mergeBack restores a failed batch to the front of pending, preserving
// chronological order (failed segments are older than anything sampled since).
func (r *Reporter) mergeBack(batch []client.Segment) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pending = append(batch, r.pending...)
}

// isAwayApp reports whether the focused window means the user is away — a
// screensaver or the Windows lock screen. These count as idle, not active time.
func isAwayApp(app string) bool {
	a := strings.ToLower(app)
	for _, m := range []string{"lockapp", "logonui", "screensaver", ".scr"} {
		if strings.Contains(a, m) {
			return true
		}
	}
	return false
}

// truncateTitle bounds title length (rune-safe) so a pathological window title
// can't bloat a request.
func truncateTitle(s string) string {
	if len(s) <= maxTitleLen {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxTitleLen {
		return s
	}
	return string(runes[:maxTitleLen])
}
