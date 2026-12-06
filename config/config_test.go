package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.DefaultOutput != "json" {
		t.Errorf("DefaultOutput: got %q, want %q", cfg.DefaultOutput, "json")
	}
	if cfg.Timeout != 30 {
		t.Errorf("Timeout: got %d, want 30", cfg.Timeout)
	}
	if cfg.LogLevel != "error" {
		t.Errorf("LogLevel: got %q, want %q", cfg.LogLevel, "error")
	}
	if !cfg.AuditLog {
		t.Error("AuditLog: got false, want true")
	}
	if cfg.ServerURL != "" {
		t.Errorf("ServerURL: got %q, want empty", cfg.ServerURL)
	}
	if cfg.Token != "" {
		t.Errorf("Token: got %q, want empty", cfg.Token)
	}
	if cfg.SkipVersionCheck {
		t.Error("SkipVersionCheck: got true, want false")
	}
}

func TestEnvVarOverridesConfigFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	// Write a config with a server_url set
	cfg := DefaultConfig()
	cfg.ServerURL = "https://original.example.com"
	cfg.Token = "original-token"
	if err := cfg.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Load the config
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Set env var and apply
	t.Setenv("VIKUNJA_URL", "https://env.example.com")
	t.Setenv("VIKUNJA_TOKEN", "env-token")
	loaded.ApplyEnv()

	if loaded.ServerURL != "https://env.example.com" {
		t.Errorf("ServerURL after ApplyEnv: got %q, want %q", loaded.ServerURL, "https://env.example.com")
	}
	if loaded.Token != "env-token" {
		t.Errorf("Token after ApplyEnv: got %q, want %q", loaded.Token, "env-token")
	}
}

func TestLoadOrCreateAutoCreates(t *testing.T) {
	dir := t.TempDir()
	// Use a nested path that doesn't exist yet
	path := filepath.Join(dir, "nested", "subdir", "config.json")

	cfg, err := LoadOrCreate(path)
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}

	// Defaults should be applied
	if cfg.DefaultOutput != "json" {
		t.Errorf("DefaultOutput: got %q, want %q", cfg.DefaultOutput, "json")
	}
	if cfg.Timeout != 30 {
		t.Errorf("Timeout: got %d, want 30", cfg.Timeout)
	}

	// File should exist on disk
	if _, err := os.Stat(path); err != nil {
		t.Errorf("config file not created: %v", err)
	}

	// Parent directory should exist
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		t.Errorf("parent dirs not created: %v", err)
	}
}

func TestLoadOrCreateLoadsExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	// Pre-create a config with a non-default value
	cfg := DefaultConfig()
	cfg.ServerURL = "https://existing.example.com"
	if err := cfg.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := LoadOrCreate(path)
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}

	if loaded.ServerURL != "https://existing.example.com" {
		t.Errorf("ServerURL: got %q, want %q", loaded.ServerURL, "https://existing.example.com")
	}
}

func TestMaskedToken(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  string
	}{
		{
			name:  "long token",
			token: "tk_abcdefghijklmnop1234",
			want:  "tk_****...1234",
		},
		{
			name:  "exactly 8 chars",
			token: "abcd1234",
			want:  "abc****...1234",
		},
		{
			name:  "short token 7 chars",
			token: "short12",
			want:  "****",
		},
		{
			name:  "empty token",
			token: "",
			want:  "****",
		},
		{
			name:  "1 char token",
			token: "x",
			want:  "****",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{Token: tt.token}
			got := cfg.MaskedToken()
			if got != tt.want {
				t.Errorf("MaskedToken(%q): got %q, want %q", tt.token, got, tt.want)
			}
		})
	}
}

func TestApplyFlags(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ApplyFlags("https://flags.example.com", "flag-token", "table", "debug", 60, false, true, true)

	if cfg.ServerURL != "https://flags.example.com" {
		t.Errorf("ServerURL: got %q", cfg.ServerURL)
	}
	if cfg.Token != "flag-token" {
		t.Errorf("Token: got %q", cfg.Token)
	}
	if cfg.DefaultOutput != "table" {
		t.Errorf("DefaultOutput: got %q", cfg.DefaultOutput)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel: got %q", cfg.LogLevel)
	}
	if cfg.Timeout != 60 {
		t.Errorf("Timeout: got %d", cfg.Timeout)
	}
	if !cfg.SkipVersionCheck {
		t.Error("SkipVersionCheck: got false, want true")
	}
	if cfg.AuditLog {
		t.Error("AuditLog: got true, want false (skipAuditLog was true)")
	}
}

func TestApplyFlagsZeroValuesDoNotOverride(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ServerURL = "https://original.example.com"
	cfg.Timeout = 45

	// All zero/false flags should not override existing values
	cfg.ApplyFlags("", "", "", "", 0, false, false, false)

	if cfg.ServerURL != "https://original.example.com" {
		t.Errorf("ServerURL should not be overridden: got %q", cfg.ServerURL)
	}
	if cfg.Timeout != 45 {
		t.Errorf("Timeout should not be overridden: got %d", cfg.Timeout)
	}
	if !cfg.AuditLog {
		t.Error("AuditLog should remain true when skipAuditLog is false")
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	original := DefaultConfig()
	original.ServerURL = "https://save-test.example.com"
	original.Token = "save-token"
	original.Timeout = 120

	if err := original.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if loaded.ServerURL != original.ServerURL {
		t.Errorf("ServerURL: got %q, want %q", loaded.ServerURL, original.ServerURL)
	}
	if loaded.Token != original.Token {
		t.Errorf("Token: got %q, want %q", loaded.Token, original.Token)
	}
	if loaded.Timeout != original.Timeout {
		t.Errorf("Timeout: got %d, want %d", loaded.Timeout, original.Timeout)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("config mode = %o, want 600", got)
	}
}

func TestSaveTightensExistingConfigPermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.ServerURL = "https://vikunja.example.com/api/v1"
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("config mode = %o, want 600", got)
	}
	if cfg.ServerURL != "https://vikunja.example.com" {
		t.Fatalf("normalized URL = %q", cfg.ServerURL)
	}
}

func TestNormalizeServerURL(t *testing.T) {
	tests := []struct {
		input string
		want  string
		ok    bool
	}{
		{"https://vikunja.example.com", "https://vikunja.example.com", true},
		{"https://vikunja.example.com/api/v1", "https://vikunja.example.com", true},
		{"https://vikunja.example.com/api/v1/", "https://vikunja.example.com", true},
		{"https://example.com/vikunja/api/v1", "https://example.com/vikunja", true},
		{"https://vikunja.example.com/api/v2", "", false},
		{"vikunja.example.com", "", false},
	}
	for _, tc := range tests {
		got, err := NormalizeServerURL(tc.input)
		if tc.ok && err != nil {
			t.Errorf("NormalizeServerURL(%q): %v", tc.input, err)
			continue
		}
		if !tc.ok && err == nil {
			t.Errorf("NormalizeServerURL(%q) unexpectedly succeeded", tc.input)
			continue
		}
		if got != tc.want {
			t.Errorf("NormalizeServerURL(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestDefaultPath(t *testing.T) {
	path := DefaultPath()
	if path == "" {
		t.Error("DefaultPath returned empty string")
	}
	// Should end with the expected suffix
	const suffix = ".config/vkj/config.json"
	if len(path) < len(suffix) || path[len(path)-len(suffix):] != suffix {
		t.Errorf("DefaultPath %q does not end with %q", path, suffix)
	}
}
