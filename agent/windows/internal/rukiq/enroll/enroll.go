// Package enroll orchestrates device enrollment: it loads saved credentials and,
// on first run (or when a new enrollment token is presented), registers the
// device with the server and persists the returned device token.
//
// Token delivery is via environment variables:
//
//	EMS_ENROLLMENT_TOKEN  one-time enrollment token from the dashboard
//	EMS_SERVER            server base URL (default http://localhost:4000)
//
// Presenting a NEW token while already enrolled performs a user-switch: the same
// hardware is re-bound to whichever employee the new token encodes, and all
// subsequent data reports under that employee's device token.
package enroll

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"time"

	"rukiq/agent/internal/rukiq/agentconfig"
	"rukiq/agent/internal/rukiq/client"
	"rukiq/agent/internal/rukiq/fingerprint"
	"rukiq/agent/internal/rukiq/sysinfo"
	"rukiq/agent/pkg/version"
)

const (
	EnvToken      = "EMS_ENROLLMENT_TOKEN"
	EnvServer     = "EMS_SERVER"
	defaultServer = "http://localhost:4000"
)

// ErrNotEnrolled is returned when there are no saved credentials and no
// enrollment token to enroll with. Callers can treat this as a soft skip.
var ErrNotEnrolled = fmt.Errorf(
	"not enrolled: set %s=<enrollment-token> (from the dashboard) and optionally %s=<url> on first run",
	EnvToken, EnvServer,
)

// EnsureEnrolled returns ready-to-use credentials, enrolling if necessary.
//
// Decision table (tokens are one-time-use server-side, so we must not re-enroll
// with a token we've already consumed — we track its hash to tell them apart):
//   - enrolled, no token                 -> reuse saved credentials
//   - enrolled, same token as last time  -> reuse (token left in env on restart)
//   - new (different) token presented     -> (re-)enroll: first run OR user switch
//   - not enrolled, no token             -> ErrNotEnrolled
func EnsureEnrolled(ctx context.Context) (*agentconfig.Config, error) {
	cfg, err := agentconfig.Load()
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}
	token := os.Getenv(EnvToken)

	if cfg.IsEnrolled() {
		if token == "" || hashToken(token) == cfg.EnrollTokenHash {
			log.Printf("[enroll] already enrolled (device %s) — reusing saved credentials", cfg.DeviceID)
			return cfg, nil
		}
	}

	if token == "" {
		return nil, ErrNotEnrolled
	}

	server := resolveServer(cfg)
	fp := fingerprint.Collect()

	if cfg.IsEnrolled() {
		log.Printf("[enroll] new enrollment token presented — switching active employee on this device")
	} else {
		log.Printf("[enroll] first run — enrolling device with server %s", server)
	}

	res, err := client.New(server).Enroll(ctx, client.EnrollRequest{
		EnrollmentToken: token,
		Hostname:        sysinfo.Hostname(),
		Platform:        sysinfo.Platform,
		OSVersion:       sysinfo.OSVersion(),
		AgentVersion:    version.Version,
		AgentVariant:    version.Variant,
		MachineID:       fp.MachineID,
		Fingerprint:     fp.Hash,
	})
	if err != nil {
		return nil, err
	}

	newCfg := &agentconfig.Config{
		APIBase:         server,
		DeviceID:        res.DeviceID,
		DeviceToken:     res.Token,
		MachineID:       fp.MachineID,
		EnrollTokenHash: hashToken(token),
		EnrolledAt:      time.Now(),
	}
	if err := newCfg.Save(); err != nil {
		// The server already consumed the one-time token, so the device is
		// registered but we couldn't persist the credentials. We deliberately do
		// NOT log the secret device token. Recovery: fix the disk/perms issue and
		// re-run with a freshly minted enrollment token.
		log.Printf("[enroll] CRITICAL: enrolled device %s but failed to save credentials to %q: %v",
			res.DeviceID, configPathForLog(), err)
		log.Printf("[enroll] recover by fixing the above error and re-running with a NEW enrollment token")
		return nil, fmt.Errorf("saving credentials: %w", err)
	}

	log.Printf("[enroll] success — device %s enrolled and credentials saved", newCfg.DeviceID)
	log.Printf("[enroll] NOTE: %s may be left set; it will not be re-used (one-time token)", EnvToken)
	return newCfg, nil
}

// hashToken returns a hex SHA-256 of an enrollment token (stored instead of the
// token itself for hygiene).
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// configPathForLog reports the config file path for diagnostics, never failing.
func configPathForLog() string {
	if p, err := agentconfig.Path(); err == nil {
		return p
	}
	return "<config path>"
}

// resolveServer prefers an explicit env override, then the previously saved base
// URL, then the dev default.
func resolveServer(cfg *agentconfig.Config) string {
	if s := os.Getenv(EnvServer); s != "" {
		return s
	}
	if cfg.IsEnrolled() && cfg.APIBase != "" {
		return cfg.APIBase
	}
	return defaultServer
}
