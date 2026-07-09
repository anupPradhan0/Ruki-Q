package version

// Set at link time, e.g.
//
//	go build -ldflags "-X rukiq/agent/pkg/version.Version=1.11.1 \
//	                    -X rukiq/agent/pkg/version.Variant=windows"
//
// Variant identifies the build flavor (windows | windows7); each is versioned
// independently and reported to the server so the dashboard can flag drift.
var (
	Version   = "0.1.0-dev"
	Variant   = "windows"
	Commit    = "unknown"
	BuildDate = "unknown"
)

// String returns a human-readable build identity.
func String() string {
	return Version + " (" + Commit + ", " + BuildDate + ")"
}
