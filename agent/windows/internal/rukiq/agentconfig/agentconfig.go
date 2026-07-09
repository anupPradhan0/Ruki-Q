// Package agentconfig persists the device credentials obtained at enrollment
// (device id + long-lived device token + server URL) to a JSON file in the
// user's config dir, written atomically with restrictive permissions.
//
// This is the Windows analogue of the Linux agent's ~/.config/ems-agent/config.json.
package agentconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const (
	// EnvConfigDir overrides the config directory (useful for service installs).
	EnvConfigDir = "EMS_CONFIG_DIR"
	dirName      = "Ruki-Q"
	fileName     = "config.json"
)

// Config holds the persisted device credentials.
type Config struct {
	APIBase         string    `json:"apiBase"`
	DeviceID        string    `json:"deviceId"`
	DeviceToken     string    `json:"deviceToken"`
	MachineID       string    `json:"machineId"`
	EnrollTokenHash string    `json:"enrollTokenHash"`
	EnrolledAt      time.Time `json:"enrolledAt"`
}

// IsEnrolled reports whether usable credentials are present.
func (c *Config) IsEnrolled() bool {
	return c != nil && c.DeviceID != "" && c.DeviceToken != ""
}

// Dir returns the directory holding the config file.
func Dir() (string, error) {
	if d := os.Getenv(EnvConfigDir); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, dirName), nil
}

// Path returns the full path to the config file.
func Path() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, fileName), nil
}

// Load reads saved credentials. A missing file is not an error — it returns an
// empty (un-enrolled) config so first-run enrollment can proceed.
func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// Save writes the credentials atomically (temp file + rename) with mode 0600.
func (c *Config) Save() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	p := filepath.Join(dir, fileName)

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	// Atomically replace the destination. replaceFile uses MoveFileEx with
	// MOVEFILE_REPLACE_EXISTING on Windows (a real atomic swap even when the
	// target exists) and os.Rename elsewhere. The previous Remove-then-Rename
	// had a crash window where BOTH the old file was gone and the rename hadn't
	// happened, leaving NO config.json and forcing a spurious re-enroll.
	if err := replaceFile(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
