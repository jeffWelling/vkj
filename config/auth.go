package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Session holds authentication tokens for a logged-in vkj session.
type Session struct {
	JWT          string `json:"jwt"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

// SessionPath returns the default session file path: ~/.config/vkj/session.json.
func SessionPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "session.json"
	}
	return filepath.Join(home, ".config", "vkj", "session.json")
}

// LoadSession reads a session JSON file from path.
func LoadSession(path string) (*Session, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Save writes the session as JSON to path with 0600 permissions.
// Parent directories are created with 0700 permissions.
func (s *Session) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.Chmod(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	data, err := json.Marshal(s)
	if err != nil {
		return err
	}

	return writePrivateFile(path, data)
}

// ClearSession deletes the session file. Errors (e.g., file not found) are ignored.
func ClearSession(path string) {
	_ = os.Remove(path)
}
