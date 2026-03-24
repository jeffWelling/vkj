package schema

import (
	"crypto/md5" //nolint:gosec
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// CachePath returns the filesystem path for a cached schema file, keyed by
// server URL. The path is ~/.cache/vkj/schema-<md5hash>.json.
func CachePath(serverURL string) string {
	hash := fmt.Sprintf("%x", md5.Sum([]byte(serverURL))) //nolint:gosec
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		cacheDir = filepath.Join(os.TempDir(), ".cache")
	}
	return filepath.Join(cacheDir, "vkj", fmt.Sprintf("schema-%s.json", hash))
}

// LoadCache reads cached schema data from path and returns it if the file
// exists and was modified within the given TTL. Returns (nil, false) if the
// cache is stale, missing, or unreadable.
func LoadCache(path string, ttl time.Duration) (json.RawMessage, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, false
	}
	if time.Since(info.ModTime()) > ttl {
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	if !json.Valid(data) {
		return nil, false
	}
	return json.RawMessage(data), true
}

// SaveCache writes data to path, creating parent directories as needed.
func SaveCache(path string, data json.RawMessage) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create cache directory %s: %w", dir, err)
	}
	return os.WriteFile(path, data, 0o644)
}
