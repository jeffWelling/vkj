package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Config holds all configuration values for the vkj CLI.
type Config struct {
	ServerURL        string `json:"server_url"`
	Token            string `json:"token"`
	DefaultOutput    string `json:"default_output"`
	Timeout          int    `json:"timeout"`
	SkipVersionCheck bool   `json:"skip_version_check"`
	LogLevel         string `json:"log_level"`
	AuditLog         bool   `json:"audit_log"`
}

// DefaultConfig returns a Config populated with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		DefaultOutput: "json",
		Timeout:       30,
		LogLevel:      "error",
		AuditLog:      true,
	}
}

// DefaultPath returns the default config file path: ~/.config/vkj/config.json.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "config.json"
	}
	return filepath.Join(home, ".config", "vkj", "config.json")
}

// Load reads a JSON config file from path, overlaying it on top of defaults.
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// LoadOrCreate loads the config file if it exists, or creates one with defaults.
// Parent directories are created as needed.
func LoadOrCreate(path string) (*Config, error) {
	_, err := os.Stat(path)
	if err == nil {
		return Load(path)
	}

	if !os.IsNotExist(err) {
		return nil, err
	}

	cfg := DefaultConfig()
	if saveErr := cfg.Save(path); saveErr != nil {
		return nil, saveErr
	}
	return cfg, nil
}

// Save writes the config as indented JSON to path, creating parent dirs as needed.
func (c *Config) Save(path string) error {
	if c.ServerURL != "" {
		normalized, err := NormalizeServerURL(c.ServerURL)
		if err != nil {
			return err
		}
		c.ServerURL = normalized
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.Chmod(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return writePrivateFile(path, data)
}

// NormalizeServerURL validates a Vikunja server URL and returns the server
// root. The legacy documented /api/v1 suffix is accepted and stripped because
// vkj adds that prefix to every endpoint. Other API-suffixed paths are rejected
// to prevent silently constructing invalid doubled or mixed-version URLs.
func NormalizeServerURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid server URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("invalid server URL %q: expected an absolute http(s) URL", raw)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("invalid server URL %q: query strings and fragments are not allowed", raw)
	}

	path := strings.TrimRight(u.Path, "/")
	lowerPath := strings.ToLower(path)
	if strings.HasSuffix(lowerPath, "/api/v1") {
		path = path[:len(path)-len("/api/v1")]
	} else if strings.Contains(lowerPath, "/api/") {
		return "", fmt.Errorf("invalid server URL %q: provide the server root, not an API-version path", raw)
	}

	u.Path = strings.TrimRight(path, "/")
	u.RawPath = ""
	return strings.TrimRight(u.String(), "/"), nil
}

func writePrivateFile(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// ApplyEnv overrides config values with VIKUNJA_URL and VIKUNJA_TOKEN if set.
func (c *Config) ApplyEnv() {
	if v := os.Getenv("VIKUNJA_URL"); v != "" {
		c.ServerURL = v
	}
	if v := os.Getenv("VIKUNJA_TOKEN"); v != "" {
		c.Token = v
	}
}

// ApplyFlags overrides config values with non-zero flag values.
func (c *Config) ApplyFlags(url, token, output, logLevel string, timeout int, insecure, skipVersionCheck, skipAuditLog bool) {
	if url != "" {
		c.ServerURL = url
	}
	if token != "" {
		c.Token = token
	}
	if output != "" {
		c.DefaultOutput = output
	}
	if logLevel != "" {
		c.LogLevel = logLevel
	}
	if timeout != 0 {
		c.Timeout = timeout
	}
	if skipVersionCheck {
		c.SkipVersionCheck = true
	}
	if skipAuditLog {
		c.AuditLog = false
	}
	// insecure is consumed by the HTTP client; stored nowhere in Config by design
	_ = insecure
}

// MaskedToken returns the token with middle characters hidden.
// Short tokens (< 8 chars) return "****". Otherwise the first 3 and last 4
// characters are preserved: "tok****last".
func (c *Config) MaskedToken() string {
	t := c.Token
	if len(t) < 8 {
		return "****"
	}
	return t[:3] + "****..." + t[len(t)-4:]
}
