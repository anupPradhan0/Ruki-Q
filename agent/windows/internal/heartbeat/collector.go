package heartbeat

import (
	"context"
	"encoding/json"
	"time"

	"rukiq/agent/pkg/jsonutil"
	"rukiq/agent/pkg/logger"
	"rukiq/agent/pkg/version"
)

// Collector emits a minimal agent heartbeat.
type Collector struct {
	log      *logger.Logger
	deviceID string
	hostname string
}

// NewCollector creates a heartbeat collector.
func NewCollector(log *logger.Logger, deviceID, hostname string) *Collector {
	return &Collector{log: log, deviceID: deviceID, hostname: hostname}
}

func (c *Collector) Name() string { return "heartbeat" }

func (c *Collector) Collect(ctx context.Context) (json.RawMessage, error) {
	_ = ctx
	report := Report{
		DeviceID:     c.deviceID,
		Hostname:     c.hostname,
		AgentVersion: version.String(),
		CollectedAt:  time.Now().UTC(),
	}
	return jsonutil.Marshal(report)
}
