package screenshot

import "time"

// Capture holds a base64-encoded PNG screenshot (when enabled).
type Capture struct {
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	Format      string    `json:"format"`
	DataBase64  string    `json:"data_base64,omitempty"`
	CollectedAt time.Time `json:"collected_at"`
}
