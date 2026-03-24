// Package audit records before/after state for all mutations performed by vkj.
// Entries are written as indented JSON files organized by date under basePath.
package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("audit: create directory %s: %w", dir, err)
	}

	resource, operation := parseOperation(entry.Operation)
	id := fmt.Sprintf("%v", entry.ResourceID)
	filename := fmt.Sprintf("%s-%s-%s-%s.json", hms, resource, operation, id)

	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return fmt.Errorf("audit: marshal entry: %w", err)
	}

	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("audit: write file %s: %w", path, err)
	}

	return nil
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
