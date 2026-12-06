package logging_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jeffWelling/vkj/logging"
)

// logEntry represents the expected JSON structure of a log line.
type logEntry struct {
	Time  string `json:"time"`
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

func parseEntry(t *testing.T, line string) map[string]string {
	t.Helper()
	line = strings.TrimSpace(line)
	if line == "" {
		t.Fatal("expected a log line, got empty string")
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("log line is not valid JSON: %v — line: %q", err, line)
	}
	return m
}

// TestLoggerWritesValidJSON verifies that a log entry contains the required
// fields (time, level, msg) and any extra key-value pairs.
func TestLoggerWritesValidJSON(t *testing.T) {
	var buf bytes.Buffer
	l := logging.New(&buf, "debug")

	l.Info("hello world", "key1", "value1", "key2", "value2")

	m := parseEntry(t, buf.String())

	// time must be parseable as RFC3339
	if _, err := time.Parse(time.RFC3339, m["time"]); err != nil {
		t.Errorf("time field %q is not RFC3339: %v", m["time"], err)
	}

	if m["level"] != "info" {
		t.Errorf("level = %q, want %q", m["level"], "info")
	}
	if m["msg"] != "hello world" {
		t.Errorf("msg = %q, want %q", m["msg"], "hello world")
	}
	if m["key1"] != "value1" {
		t.Errorf("key1 = %q, want %q", m["key1"], "value1")
	}
	if m["key2"] != "value2" {
		t.Errorf("key2 = %q, want %q", m["key2"], "value2")
	}
}

// TestLoggerAllLevels verifies each log method emits the right level string.
func TestLoggerAllLevels(t *testing.T) {
	cases := []struct {
		method string
		want   string
		emit   func(l *logging.Logger)
	}{
		{"Error", "error", func(l *logging.Logger) { l.Error("e") }},
		{"Warn", "warn", func(l *logging.Logger) { l.Warn("w") }},
		{"Info", "info", func(l *logging.Logger) { l.Info("i") }},
		{"Debug", "debug", func(l *logging.Logger) { l.Debug("d") }},
	}

	for _, tc := range cases {
		t.Run(tc.method, func(t *testing.T) {
			var buf bytes.Buffer
			l := logging.New(&buf, "debug")
			tc.emit(l)
			m := parseEntry(t, buf.String())
			if m["level"] != tc.want {
				t.Errorf("level = %q, want %q", m["level"], tc.want)
			}
		})
	}
}

// TestLevelFiltering verifies that a logger at "error" level suppresses
// warn, info, and debug messages.
func TestLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	l := logging.New(&buf, "error")

	l.Error("this should appear")
	l.Warn("this should not appear")
	l.Info("this should not appear either")
	l.Debug("definitely not")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 log line, got %d: %v", len(lines), lines)
	}

	m := parseEntry(t, lines[0])
	if m["level"] != "error" {
		t.Errorf("level = %q, want %q", m["level"], "error")
	}
}

// TestLevelFilteringWarn verifies that a "warn" logger passes error+warn but
// suppresses info and debug.
func TestLevelFilteringWarn(t *testing.T) {
	var buf bytes.Buffer
	l := logging.New(&buf, "warn")

	l.Error("error msg")
	l.Warn("warn msg")
	l.Info("info msg — suppressed")
	l.Debug("debug msg — suppressed")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 log lines, got %d: %v", len(lines), lines)
	}
}

// TestNopLogger verifies that the Nop logger produces no output.
func TestNopLogger(t *testing.T) {
	l := logging.Nop()

	// Capture would fail if Nop writes anywhere visible; we just verify
	// no panic and method calls succeed silently.
	l.Error("error")
	l.Warn("warn")
	l.Info("info")
	l.Debug("debug")
	// No assertions needed beyond "no panic"; io.Discard swallows everything.
}

// TestFromFileEmptyPathReturnsNop verifies that FromFile("", ...) returns a
// logger that discards all output (behaves like Nop).
func TestFromFileEmptyPathReturnsNop(t *testing.T) {
	l, err := logging.FromFile("", "debug")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Call methods — they must not panic and must not write anywhere visible.
	l.Info("should be discarded")
	l.Error("also discarded")
}

// TestFromFileWritesToFile verifies that FromFile with a real path produces a
// log entry in the file.
func TestFromFileWritesToFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.log")

	l, err := logging.FromFile(path, "debug")
	if err != nil {
		t.Fatalf("FromFile error: %v", err)
	}

	l.Info("file log message")

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading log file: %v", err)
	}

	m := parseEntry(t, string(data))
	if m["msg"] != "file log message" {
		t.Errorf("msg = %q, want %q", m["msg"], "file log message")
	}
	if m["level"] != "info" {
		t.Errorf("level = %q, want %q", m["level"], "info")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("log mode = %o, want 600", got)
	}
}

func TestFromFileTightensExistingPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.log")
	if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := logging.FromFile(path, "info"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("log mode = %o, want 600", got)
	}
}

// TestParseLevelDefaults verifies that unknown level strings default to error.
func TestParseLevelDefaults(t *testing.T) {
	var buf bytes.Buffer
	l := logging.New(&buf, "unknown-level")

	// At error level, only Error calls should produce output.
	l.Warn("suppressed")
	l.Info("suppressed")

	if buf.Len() != 0 {
		t.Errorf("expected no output for warn/info at error level, got: %q", buf.String())
	}

	l.Error("visible")
	if buf.Len() == 0 {
		t.Error("expected output for error call, got nothing")
	}
}
