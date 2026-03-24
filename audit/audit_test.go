package audit_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jeffWelling/vkj/audit"
)

func TestRecord_CreatesCorrectDirectoryStructure(t *testing.T) {
	base := t.TempDir()
	ts := "2024-06-15T10:30:45Z"

	entry := audit.Entry{
		Timestamp:  ts,
		Operation:  "task.create",
		ResourceID: 42,
		Command:    "vkj task create",
		Before:     nil,
		After:      map[string]interface{}{"id": 42, "title": "New task"},
	}

	if err := audit.Record(base, entry); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	expectedDir := filepath.Join(base, "2024", "06", "15")
	info, err := os.Stat(expectedDir)
	if err != nil {
		t.Fatalf("expected directory %s to exist: %v", expectedDir, err)
	}
	if !info.IsDir() {
		t.Fatalf("expected %s to be a directory", expectedDir)
	}
}

func TestRecord_CreatesFileWithCorrectFilenamePattern(t *testing.T) {
	base := t.TempDir()
	ts := "2024-06-15T10:30:45Z"

	entry := audit.Entry{
		Timestamp:  ts,
		Operation:  "task.update",
		ResourceID: 7,
		Command:    "vkj task update 7",
		Before:     map[string]interface{}{"title": "Old"},
		After:      map[string]interface{}{"title": "New"},
	}

	if err := audit.Record(base, entry); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	dir := filepath.Join(base, "2024", "06", "15")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("could not read directory: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 file, got %d", len(entries))
	}

	name := entries[0].Name()
	// Expected pattern: HHMMSS-task-update-7.json
	if !strings.HasPrefix(name, "103045-") {
		t.Errorf("filename %q does not start with time prefix 103045-", name)
	}
	if !strings.Contains(name, "task") {
		t.Errorf("filename %q does not contain resource 'task'", name)
	}
	if !strings.Contains(name, "update") {
		t.Errorf("filename %q does not contain operation 'update'", name)
	}
	if !strings.HasSuffix(name, ".json") {
		t.Errorf("filename %q does not have .json extension", name)
	}
}

func TestRecord_WritesValidJSONWithAllFields(t *testing.T) {
	base := t.TempDir()
	ts := "2024-06-15T10:30:45Z"

	entry := audit.Entry{
		Timestamp:  ts,
		Operation:  "task.update",
		ResourceID: 99,
		Command:    "vkj task update 99",
		Before:     map[string]interface{}{"title": "Before title"},
		After:      map[string]interface{}{"title": "After title"},
	}

	if err := audit.Record(base, entry); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	dir := filepath.Join(base, "2024", "06", "15")
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("could not read directory: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if err != nil {
		t.Fatalf("could not read file: %v", err)
	}

	var result audit.Entry
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("file is not valid JSON: %v", err)
	}

	if result.Timestamp != entry.Timestamp {
		t.Errorf("Timestamp mismatch: got %q want %q", result.Timestamp, entry.Timestamp)
	}
	if result.Operation != entry.Operation {
		t.Errorf("Operation mismatch: got %q want %q", result.Operation, entry.Operation)
	}
	if result.Command != entry.Command {
		t.Errorf("Command mismatch: got %q want %q", result.Command, entry.Command)
	}
	if result.Before == nil {
		t.Error("Before field is nil, expected a value")
	}
	if result.After == nil {
		t.Error("After field is nil, expected a value")
	}
}

func TestRecord_CreateEntryWithNilBefore(t *testing.T) {
	base := t.TempDir()
	ts := "2024-06-15T10:30:45Z"

	entry := audit.Entry{
		Timestamp:  ts,
		Operation:  "task.create",
		ResourceID: 1,
		Command:    "vkj task create",
		Before:     nil,
		After:      map[string]interface{}{"id": 1, "title": "First task"},
	}

	if err := audit.Record(base, entry); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	dir := filepath.Join(base, "2024", "06", "15")
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("could not read directory: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if err != nil {
		t.Fatalf("could not read file: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("file is not valid JSON: %v", err)
	}

	// "before" key must be present and null
	val, exists := raw["before"]
	if !exists {
		t.Error("'before' key missing from JSON")
	}
	if val != nil {
		t.Errorf("'before' should be null, got %v", val)
	}

	if raw["after"] == nil {
		t.Error("'after' should not be null for a create operation")
	}
}

func TestRecord_DeleteEntryWithNilAfter(t *testing.T) {
	base := t.TempDir()
	ts := "2024-06-15T10:30:45Z"

	entry := audit.Entry{
		Timestamp:  ts,
		Operation:  "task.delete",
		ResourceID: 5,
		Command:    "vkj task delete 5",
		Before:     map[string]interface{}{"id": 5, "title": "Doomed task"},
		After:      nil,
	}

	if err := audit.Record(base, entry); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	dir := filepath.Join(base, "2024", "06", "15")
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("could not read directory: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if err != nil {
		t.Fatalf("could not read file: %v", err)
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("file is not valid JSON: %v", err)
	}

	// "after" key must be present and null
	val, exists := raw["after"]
	if !exists {
		t.Error("'after' key missing from JSON")
	}
	if val != nil {
		t.Errorf("'after' should be null, got %v", val)
	}

	if raw["before"] == nil {
		t.Error("'before' should not be null for a delete operation")
	}
}

func TestBasePath(t *testing.T) {
	p := audit.BasePath()
	if !strings.Contains(p, ".config/vkj/audit") {
		t.Errorf("BasePath() = %q, expected it to contain .config/vkj/audit", p)
	}
	if !strings.HasSuffix(p, "/") {
		t.Errorf("BasePath() = %q, expected trailing slash", p)
	}
}

func TestRecord_TimestampWithoutZ(t *testing.T) {
	base := t.TempDir()
	// RFC3339 without Z suffix
	ts := time.Date(2024, 3, 7, 9, 5, 3, 0, time.UTC).Format(time.RFC3339)

	entry := audit.Entry{
		Timestamp:  ts,
		Operation:  "task.update",
		ResourceID: 3,
		Command:    "vkj task update 3",
		Before:     map[string]interface{}{"x": 1},
		After:      map[string]interface{}{"x": 2},
	}

	if err := audit.Record(base, entry); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	expectedDir := filepath.Join(base, "2024", "03", "07")
	if _, err := os.Stat(expectedDir); err != nil {
		t.Fatalf("expected directory %s: %v", expectedDir, err)
	}

	files, err := os.ReadDir(expectedDir)
	if err != nil {
		t.Fatalf("could not read dir: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if !strings.HasPrefix(files[0].Name(), "090503-") {
		t.Errorf("filename %q expected to start with 090503-", files[0].Name())
	}
}
