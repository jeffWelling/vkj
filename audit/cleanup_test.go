package audit_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jeffWelling/vkj/audit"
)

const maxAge = 90 * 24 * time.Hour

// makeAuditFile creates a fake audit JSON file at the given path and sets its
// modification time to mtime.
func makeAuditFile(t *testing.T, path string, mtime time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte(`{"operation":"task.update"}`), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatalf("Chtimes: %v", err)
	}
}

func TestCleanup_OldEntriesAreDeleted(t *testing.T) {
	base := t.TempDir()
	now := time.Now()
	old := now.Add(-100 * 24 * time.Hour) // 100 days ago — beyond 90-day limit

	oldFile := filepath.Join(base, "2023", "01", "01", "120000-task-update-1.json")
	makeAuditFile(t, oldFile, old)

	if err := audit.Cleanup(base, maxAge); err != nil {
		t.Fatalf("Cleanup error: %v", err)
	}

	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Error("old file should have been deleted but still exists")
	}
}

func TestCleanup_RecentEntriesArePreserved(t *testing.T) {
	base := t.TempDir()
	now := time.Now()
	recent := now.Add(-30 * 24 * time.Hour) // 30 days ago — within 90-day limit

	year := recent.Format("2006")
	month := recent.Format("01")
	day := recent.Format("02")
	recentFile := filepath.Join(base, year, month, day, "120000-task-update-2.json")
	makeAuditFile(t, recentFile, recent)

	if err := audit.Cleanup(base, maxAge); err != nil {
		t.Fatalf("Cleanup error: %v", err)
	}

	if _, err := os.Stat(recentFile); err != nil {
		t.Errorf("recent file should be preserved but got error: %v", err)
	}
}

func TestCleanup_EmptyDateDirectoriesAreRemoved(t *testing.T) {
	base := t.TempDir()
	now := time.Now()
	old := now.Add(-100 * 24 * time.Hour)

	oldFile := filepath.Join(base, "2023", "01", "01", "120000-task-update-3.json")
	makeAuditFile(t, oldFile, old)

	if err := audit.Cleanup(base, maxAge); err != nil {
		t.Fatalf("Cleanup error: %v", err)
	}

	// Day directory should be removed (was empty after file deletion)
	dayDir := filepath.Join(base, "2023", "01", "01")
	if _, err := os.Stat(dayDir); !os.IsNotExist(err) {
		t.Error("empty day directory should have been removed")
	}

	// Month directory should be removed
	monthDir := filepath.Join(base, "2023", "01")
	if _, err := os.Stat(monthDir); !os.IsNotExist(err) {
		t.Error("empty month directory should have been removed")
	}

	// Year directory should be removed
	yearDir := filepath.Join(base, "2023")
	if _, err := os.Stat(yearDir); !os.IsNotExist(err) {
		t.Error("empty year directory should have been removed")
	}
}

func TestCleanup_SkipsIfLastCleanupWithin24Hours(t *testing.T) {
	base := t.TempDir()
	now := time.Now()
	old := now.Add(-100 * 24 * time.Hour)

	oldFile := filepath.Join(base, "2023", "01", "01", "120000-task-update-4.json")
	makeAuditFile(t, oldFile, old)

	// Write a .last-cleanup file with a recent timestamp (30 minutes ago)
	lastCleanup := filepath.Join(base, ".last-cleanup")
	recent := now.Add(-30 * time.Minute)
	if err := os.WriteFile(lastCleanup, []byte(recent.Format(time.RFC3339)), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Chtimes(lastCleanup, recent, recent); err != nil {
		t.Fatalf("Chtimes: %v", err)
	}

	if err := audit.Cleanup(base, maxAge); err != nil {
		t.Fatalf("Cleanup error: %v", err)
	}

	// Old file should NOT be deleted because cleanup was skipped
	if _, err := os.Stat(oldFile); err != nil {
		t.Errorf("old file should be preserved (cleanup skipped) but got: %v", err)
	}
}

func TestCleanup_RunsIfLastCleanupOlderThan24Hours(t *testing.T) {
	base := t.TempDir()
	now := time.Now()
	old := now.Add(-100 * 24 * time.Hour)

	oldFile := filepath.Join(base, "2023", "01", "01", "120000-task-update-5.json")
	makeAuditFile(t, oldFile, old)

	// Write a .last-cleanup file with a stale timestamp (25 hours ago)
	lastCleanup := filepath.Join(base, ".last-cleanup")
	stale := now.Add(-25 * time.Hour)
	if err := os.WriteFile(lastCleanup, []byte(stale.Format(time.RFC3339)), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Chtimes(lastCleanup, stale, stale); err != nil {
		t.Fatalf("Chtimes: %v", err)
	}

	if err := audit.Cleanup(base, maxAge); err != nil {
		t.Fatalf("Cleanup error: %v", err)
	}

	// Old file SHOULD be deleted because last cleanup was stale
	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Error("old file should have been deleted but still exists")
	}

	// .last-cleanup should have been updated
	info, err := os.Stat(lastCleanup)
	if err != nil {
		t.Fatalf("could not stat .last-cleanup: %v", err)
	}
	if time.Since(info.ModTime()) > 5*time.Second {
		t.Error(".last-cleanup was not updated after cleanup ran")
	}
}
