//go:build !windows

package focus

type stub struct{}

// New returns a no-op provider for non-Windows dev builds.
func New() Provider { return stub{} }

func (stub) Current() Info { return Info{} }
