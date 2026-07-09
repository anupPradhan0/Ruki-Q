// Package session manages the monitoring-session lifecycle: it tells the server
// when the agent starts (PC boot) and when it stops (shutdown / logout).
//
// Start is best-effort — if it fails (server down, monitoring feature off) the
// agent still tracks; reporting just won't be tied to a session until it
// succeeds. End runs during shutdown, when the main context is already cancelled
// and the network may be tearing down, so it uses its own short-lived context.
package session

import (
	"context"
	"log"
	"sync"
	"time"

	"rukiq/agent/internal/rukiq/client"
)

// endTimeout bounds the shutdown session-end call so it can't hang service stop.
const endTimeout = 5 * time.Second

// Retry bounds for opening a session — the network is often not up yet at boot.
const (
	startBackoffInitial = 1 * time.Second
	startBackoffMax     = 1 * time.Minute
)

// Manager owns the current session id and talks to the server.
type Manager struct {
	client      *client.Client
	deviceToken string

	mu        sync.Mutex
	sessionID string
}

// New builds a session manager for an enrolled device.
func New(c *client.Client, deviceToken string) *Manager {
	return &Manager{client: c, deviceToken: deviceToken}
}

// SessionID returns the current session id, or "" if none is open. Safe for
// concurrent use — the reporter reads it at flush time so it always tags data
// with the active session (and picks up a user switch automatically).
func (m *Manager) SessionID() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessionID
}

// Start opens a session, retrying with exponential backoff until it succeeds or
// ctx is cancelled. Retrying matters because the network is frequently not up
// yet at boot; without it the reporter would buffer activity forever and never
// flush (it only flushes once a session id exists). Run this in a goroutine.
func (m *Manager) Start(ctx context.Context) {
	backoff := startBackoffInitial
	for {
		res, err := m.client.StartSession(ctx, m.deviceToken)
		if err == nil {
			m.mu.Lock()
			m.sessionID = res.SessionID
			m.mu.Unlock()
			log.Printf("[session] started %s at %s", res.SessionID, res.StartedAt)
			return
		}
		log.Printf("[session] could not start session (retrying in %s): %v", backoff, err)

		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
			backoff *= 2
			if backoff > startBackoffMax {
				backoff = startBackoffMax
			}
		}
	}
}

// End closes the session if one is open. Uses a fresh, time-bounded context
// because it runs after the main context has been cancelled on shutdown.
func (m *Manager) End() {
	m.mu.Lock()
	id := m.sessionID
	m.mu.Unlock()
	if id == "" {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), endTimeout)
	defer cancel()
	if err := m.client.EndSession(ctx, m.deviceToken, id); err != nil {
		// Keep sessionID set: the call failed, so leaving it in place lets a
		// subsequent End() retry close it instead of silently dropping it. The
		// server also reaps the dangling session on next boot as a backstop.
		log.Printf("[session] could not end session %s (server will reap it on next boot): %v", id, err)
		return
	}
	m.mu.Lock()
	m.sessionID = ""
	m.mu.Unlock()
	log.Printf("[session] ended %s", id)
}
