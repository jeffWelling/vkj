package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const lastCleanupFile = ".last-cleanup"

// Cleanup removes audit entries older than maxAge and prunes empty date directories.
// It reads basePath/.last-cleanup to avoid running more than once every 24 hours.
func Cleanup(basePath string, maxAge time.Duration) error {
	lastCleanup := filepath.Join(basePath, lastCleanupFile)

	// Check whether cleanup ran recently enough to skip.
	if info, err := os.Stat(lastCleanup); err == nil {
		if time.Since(info.ModTime()) < 24*time.Hour {
			return nil
		}
	}

	cutoff := time.Now().Add(-maxAge)

	// Walk and collect files to delete.
	var toDelete []string
	err := filepath.Walk(basePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// Skip the basePath itself and the .last-cleanup sentinel.
		if path == basePath || filepath.Base(path) == lastCleanupFile {
			return nil
		}
		if !info.IsDir() && info.ModTime().Before(cutoff) {
			toDelete = append(toDelete, path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("audit cleanup: walk: %w", err)
	}

	for _, f := range toDelete {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("audit cleanup: remove %s: %w", f, err)
		}
	}

	// Remove empty date directories (day → month → year).
	if err := removeEmptyDirs(basePath); err != nil {
		return fmt.Errorf("audit cleanup: remove empty dirs: %w", err)
	}

	// Update the sentinel file.
	if err := os.MkdirAll(basePath, 0o700); err != nil {
		return fmt.Errorf("audit cleanup: create %s: %w", basePath, err)
	}
	if err := os.Chmod(basePath, 0o700); err != nil {
		return fmt.Errorf("audit cleanup: secure %s: %w", basePath, err)
	}
	if err := writePrivateFile(lastCleanup, []byte(time.Now().Format(time.RFC3339))); err != nil {
		return fmt.Errorf("audit cleanup: write %s: %w", lastCleanup, err)
	}

	return nil
}

// removeEmptyDirs performs a bottom-up walk removing directories that contain
// no files (only subdirectories are allowed to exist; directories with files are kept).
// It stops at basePath and will not remove basePath itself.
func removeEmptyDirs(basePath string) error {
	// We need a bottom-up traversal. filepath.Walk is top-down, so we collect
	// directories in order and then process them in reverse.
	var dirs []string
	err := filepath.Walk(basePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && path != basePath {
			dirs = append(dirs, path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	// Process deepest directories first.
	for i := len(dirs) - 1; i >= 0; i-- {
		entries, err := os.ReadDir(dirs[i])
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		if len(entries) == 0 {
			if err := os.Remove(dirs[i]); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}
