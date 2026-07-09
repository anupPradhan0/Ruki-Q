// Package fingerprint derives a stable per-machine identifier so the server can
// recognise the same hardware across re-enrollments. On Windows it uses the
// registry MachineGuid; it falls back to the hostname if that is unavailable.
package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
)

// Fingerprint is a stable machine identity.
type Fingerprint struct {
	// MachineID is the raw stable id (MachineGuid on Windows).
	MachineID string
	// Hash is a hex SHA-256 of the machine id, safe to send/log.
	Hash string
}

// Collect gathers the machine fingerprint, never failing (falls back to a
// hostname-derived id so enrollment can still proceed).
func Collect() Fingerprint {
	id := machineID()
	if id == "" {
		h, _ := os.Hostname()
		id = "host:" + h
	}
	sum := sha256.Sum256([]byte(id))
	return Fingerprint{MachineID: id, Hash: hex.EncodeToString(sum[:])}
}
