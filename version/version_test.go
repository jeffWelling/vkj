package version

import "testing"

func TestIsNewerThan(t *testing.T) {
	tests := []struct {
		serverVersion string
		maxTested     string
		want          bool
	}{
		{"2.2.0", "2.2.0", false},
		{"2.3.0", "2.2.0", true},
		{"2.2.1", "2.2.0", true},
		{"2.1.0", "2.2.0", false},
		{"3.0.0", "2.2.0", true},
		{"1.9.9", "2.0.0", false},
		{"2.2.0", "2.2.1", false},
		{"v2.8.0", "2.8.0", false},
		{"v2.8.1", "2.8.0", true},
		{"2.8.0", "v2.8.1", false},
	}
	for _, tc := range tests {
		got := IsNewerThan(tc.serverVersion, tc.maxTested)
		if got != tc.want {
			t.Errorf("IsNewerThan(%q, %q) = %v, want %v",
				tc.serverVersion, tc.maxTested, got, tc.want)
		}
	}
}
