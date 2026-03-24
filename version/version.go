package version

// Set via -ldflags at build time
var (
	Version   = "0.0.1"
	GitCommit = "unknown"
	BuildDate = "unknown"

	// Highest Vikunja server version we've tested against
	MaxTestedServerVersion = "2.2.0"
)
