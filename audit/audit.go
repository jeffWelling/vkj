// Package audit records before/after state for all mutations performed by vkj.
// Entries are written as indented JSON files organized by date under basePath.
package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Entry captures a single mutation event.
type Entry struct {
	Timestamp  string      `json:"timestamp"`
	Operation  string      `json:"operation"`
	ResourceID interface{} `json:"resource_id"`
	Command    string      `json:"command"`
	Before     interface{} `json:"before"`
	After      interface{} `json:"after"`
}

// BasePath returns the default audit log directory.
func BasePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "vkj", "audit") + "/"
	}
	return filepath.Join(home, ".config", "vkj", "audit") + "/"
}

// Record writes an audit entry to basePath/YYYY/MM/DD/HHMMSS-<resource>-<operation>-<id>.json.
func Record(basePath string, entry Entry) error {
	t, err := time.Parse(time.RFC3339, entry.Timestamp)
	if err != nil {
		return fmt.Errorf("audit: parse timestamp %q: %w", entry.Timestamp, err)
	}

	year := t.Format("2006")
	month := t.Format("01")
	day := t.Format("02")
	hms := t.Format("150405")

	dir := filepath.Join(basePath, year, month, day)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("audit: create directory %s: %w", dir, err)
	}
	if err := makePrivateDirs(basePath, dir); err != nil {
		return fmt.Errorf("audit: secure directory %s: %w", dir, err)
	}

	resource, operation := parseOperation(entry.Operation)
	id := fmt.Sprintf("%v", entry.ResourceID)
	filename := fmt.Sprintf("%s-%s-%s-%s.json", hms, resource, operation, id)

	entry.Command = redactCommand(entry.Command)
	raw, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("audit: marshal entry: %w", err)
	}
	var safe interface{}
	if err := json.Unmarshal(raw, &safe); err != nil {
		return fmt.Errorf("audit: prepare entry for redaction: %w", err)
	}
	redactSecrets(safe)
	data, err := json.MarshalIndent(safe, "", "  ")
	if err != nil {
		return fmt.Errorf("audit: marshal redacted entry: %w", err)
	}

	path := filepath.Join(dir, filename)
	if err := writePrivateFile(path, data); err != nil {
		return fmt.Errorf("audit: write file %s: %w", path, err)
	}

	return nil
}

var (
	commandSecretFlag = regexp.MustCompile(`(?i)(--(?:token|password|secret|api[_-]?key)(?:=|\s+))([^\s]+)`)
	commandJSONSecret = regexp.MustCompile(`(?i)(["'](?:token|password|secret|api[_-]?key|authorization)["']\s*:\s*)(["'][^"']*["']|[^,}\s]+)`)
)

func redactCommand(command string) string {
	command = commandSecretFlag.ReplaceAllString(command, `${1}[REDACTED]`)
	return commandJSONSecret.ReplaceAllString(command, `${1}"[REDACTED]"`)
}

func redactSecrets(value interface{}) {
	switch typed := value.(type) {
	case map[string]interface{}:
		for key, child := range typed {
			if isSecretKey(key) {
				typed[key] = "[REDACTED]"
				continue
			}
			redactSecrets(child)
		}
	case []interface{}:
		for _, child := range typed {
			redactSecrets(child)
		}
	}
}

func isSecretKey(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(key, "-", ""), "_", ""))
	return strings.Contains(normalized, "password") ||
		strings.Contains(normalized, "token") ||
		strings.Contains(normalized, "secret") ||
		strings.Contains(normalized, "credential") ||
		normalized == "authorization" || normalized == "apikey"
}

func makePrivateDirs(basePath, dir string) error {
	base := filepath.Clean(basePath)
	current := filepath.Clean(dir)
	for {
		if err := os.Chmod(current, 0o700); err != nil {
			return err
		}
		if current == base {
			return nil
		}
		parent := filepath.Dir(current)
		if parent == current || !strings.HasPrefix(current, base+string(os.PathSeparator)) {
			return nil
		}
		current = parent
	}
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

// parseOperation splits "resource.operation" into its two components.
// If the operation has no dot, both resource and operation return the full string.
func parseOperation(op string) (resource, operation string) {
	parts := strings.SplitN(op, ".", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return op, op
}
