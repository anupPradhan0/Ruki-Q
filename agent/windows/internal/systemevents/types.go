package systemevents

import "time"

// EventType identifies a system power/session/display event.
type EventType string

const (
	EventAgentStart  EventType = "agent_start"
	EventBoot        EventType = "boot"
	EventShutdown    EventType = "shutdown"
	EventSleep       EventType = "sleep"
	EventResume      EventType = "resume"
	EventLock        EventType = "lock"
	EventUnlock      EventType = "unlock"
	EventDisplayOff  EventType = "display_off"
	EventDisplayOn   EventType = "display_on"
	EventLogon       EventType = "logon"
	EventLogoff      EventType = "logoff"
)

// Event is a single system state change.
type Event struct {
	Type       EventType `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	Detail     string    `json:"detail,omitempty"`
}

// Report is telemetry module "systemevents".
type Report struct {
	Events      []Event   `json:"events"`
	CollectedAt time.Time `json:"collected_at"`
}
