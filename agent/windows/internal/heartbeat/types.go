package heartbeat

import (
	"time"
)

// Report is telemetry module "heartbeat".
type Report struct {
	DeviceID    string    `json:"device_id"`
	Hostname    string    `json:"hostname"`
	AgentVersion string   `json:"agent_version"`
	CollectedAt time.Time `json:"collected_at"`
}
