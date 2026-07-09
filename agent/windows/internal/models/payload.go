package models

import (
	"encoding/json"
	"time"
)

// Payload is the envelope sent to the backend API.
type Payload struct {
	AgentID     string          `json:"agent_id"`
	Hostname    string          `json:"hostname"`
	CollectedAt time.Time       `json:"collected_at"`
	Module      string          `json:"module"`
	Data        json.RawMessage `json:"data"`
}
