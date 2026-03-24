package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSessionSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")

	original := &Session{
		JWT:          "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.test.sig",
		RefreshToken: "refresh-abc123",
	}

	if err := original.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Verify file permissions are 0600
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file permissions: got %o, want 600", perm)
	}

	loaded, err := LoadSession(path)
	if err != nil {
		t.Fatalf("LoadSession: %v", err)
	}

	if loaded.JWT != original.JWT {
		t.Errorf("JWT: got %q, want %q", loaded.JWT, original.JWT)
	}
	if loaded.RefreshToken != original.RefreshToken {
		t.Errorf("RefreshToken: got %q, want %q", loaded.RefreshToken, original.RefreshToken)
	}
}

func TestSessionSaveWithoutRefreshToken(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")

	original := &Session{
		JWT: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.test.sig",
	}

	if err := original.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := LoadSession(path)
	if err != nil {
		t.Fatalf("LoadSession: %v", err)
	}

	if loaded.JWT != original.JWT {
		t.Errorf("JWT: got %q, want %q", loaded.JWT, original.JWT)
	}
	if loaded.RefreshToken != "" {
		t.Errorf("RefreshToken: got %q, want empty", loaded.RefreshToken)
	}
}

func TestClearSessionDeletesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")

	s := &Session{JWT: "some-jwt"}
	if err := s.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Confirm the file exists before clearing
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file should exist before ClearSession: %v", err)
	}

	ClearSession(path)

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("file should not exist after ClearSession, got: %v", err)
	}
}

func TestClearSessionOnMissingFileIsNoOp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nonexistent.json")

	// Should not panic or return an error
	ClearSession(path)
}

func TestSessionSaveCreatesParentDirs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "deep", "session.json")

	s := &Session{JWT: "jwt-token"}
	if err := s.Save(path); err != nil {
		t.Fatalf("Save with nested path: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Errorf("file not created at nested path: %v", err)
	}

	// Parent dirs should have 0700 permissions
	parentInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatalf("Stat parent dir: %v", err)
	}
	if perm := parentInfo.Mode().Perm(); perm != 0o700 {
		t.Errorf("parent dir permissions: got %o, want 700", perm)
	}
}

func TestLoadSessionMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "no-such-session.json")

	_, err := LoadSession(path)
	if err == nil {
		t.Error("LoadSession on missing file should return an error")
	}
	if !os.IsNotExist(err) {
		t.Errorf("expected os.IsNotExist error, got: %v", err)
	}
}

func TestSessionPath(t *testing.T) {
	path := SessionPath()
	if path == "" {
		t.Error("SessionPath returned empty string")
	}
	const suffix = ".config/vkj/session.json"
	if len(path) < len(suffix) || path[len(path)-len(suffix):] != suffix {
		t.Errorf("SessionPath %q does not end with %q", path, suffix)
	}
}
