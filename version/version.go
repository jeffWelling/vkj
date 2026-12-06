package version

import "strings"

// Set via -ldflags at build time
var (
	Version   = "0.0.1"
	GitCommit = "unknown"
	BuildDate = "unknown"

	// Highest Vikunja server version we've tested against
	MaxTestedServerVersion = "2.8.0"
)

// IsNewerThan returns true if serverVersion is strictly greater than maxTested.
// Both arguments must be semver strings of the form "MAJOR.MINOR.PATCH".
// Any component that cannot be parsed as an integer is treated as 0.
func IsNewerThan(serverVersion, maxTested string) bool {
	sv := parseSemver(serverVersion)
	mt := parseSemver(maxTested)
	for i := range sv {
		if sv[i] > mt[i] {
			return true
		}
		if sv[i] < mt[i] {
			return false
		}
	}
	return false
}

// parseSemver splits a "MAJOR.MINOR.PATCH" string into a [3]int.
func parseSemver(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	parts := strings.SplitN(v, ".", 3)
	var result [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n := 0
		for _, c := range parts[i] {
			if c >= '0' && c <= '9' {
				n = n*10 + int(c-'0')
			} else {
				break
			}
		}
		result[i] = n
	}
	return result
}
