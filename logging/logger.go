// Package logging provides a structured JSON logger with level filtering.
// Log entries are written as NDJSON (one JSON object per line) with fields:
// "time" (RFC3339 UTC), "level", "msg", and any additional key-value pairs.
package logging

import (
	"encoding/json"
	"io"
	"os"
	"time"
)

// Level represents the severity of a log message. Lower values are more severe.
type Level int

const (
	LevelError Level = 0
	LevelWarn  Level = 1
	LevelInfo  Level = 2
	LevelDebug Level = 3
)

// levelName maps Level values to their string representations used in log output.
var levelName = map[Level]string{
	LevelError: "error",
	LevelWarn:  "warn",
	LevelInfo:  "info",
	LevelDebug: "debug",
}

// ParseLevel converts a string to a Level. Unrecognized strings return LevelError.
func ParseLevel(s string) Level {
	switch s {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn":
		return LevelWarn
	default:
		return LevelError
	}
}

// Logger writes structured JSON log entries to an io.Writer, filtered by level.
type Logger struct {
	w     io.Writer
	level Level
	enc   *json.Encoder
}

// New creates a Logger that writes to w at the given level string.
func New(w io.Writer, level string) *Logger {
	enc := json.NewEncoder(w)
	return &Logger{
		w:     w,
		level: ParseLevel(level),
		enc:   enc,
	}
}

// Nop returns a Logger that discards all output.
func Nop() *Logger {
	return New(io.Discard, "error")
}

// FromFile creates a Logger that appends to the file at path. If path is empty,
// a Nop logger is returned. Returns an error if the file cannot be opened.
func FromFile(path, level string) (*Logger, error) {
	if path == "" {
		return Nop(), nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return nil, err
	}
	return New(f, level), nil
}

// log writes a single JSON entry if msg's level is within the configured threshold.
func (l *Logger) log(lvl Level, msg string, kvs ...string) {
	if lvl > l.level {
		return
	}

	entry := make(map[string]string, 3+len(kvs)/2)
	entry["time"] = time.Now().UTC().Format(time.RFC3339)
	entry["level"] = levelName[lvl]
	entry["msg"] = msg

	for i := 0; i+1 < len(kvs); i += 2 {
		entry[kvs[i]] = kvs[i+1]
	}

	// Ignore encoder errors — loggers should not crash callers.
	_ = l.enc.Encode(entry) //nolint:errcheck
}

// Error logs a message at error level.
func (l *Logger) Error(msg string, kvs ...string) { l.log(LevelError, msg, kvs...) }

// Warn logs a message at warn level.
func (l *Logger) Warn(msg string, kvs ...string) { l.log(LevelWarn, msg, kvs...) }

// Info logs a message at info level.
func (l *Logger) Info(msg string, kvs ...string) { l.log(LevelInfo, msg, kvs...) }

// Debug logs a message at debug level.
func (l *Logger) Debug(msg string, kvs ...string) { l.log(LevelDebug, msg, kvs...) }
