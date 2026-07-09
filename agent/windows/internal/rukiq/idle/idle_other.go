//go:build !windows

package idle

import "time"

type stub struct{}

// New returns a no-op provider for non-Windows dev builds.
func New(threshold time.Duration) Provider { return stub{} }

func (stub) IsIdle() bool { return false }
