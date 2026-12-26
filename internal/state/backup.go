package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// BackupPath is where the backup-only adapters are saved, next to the speed limits.
func BackupPath(dir string) string { return filepath.Join(limitsDir(dir), "backup.json") }

// LoadBackups reads the saved backup-only adapter names. A missing file means none.
func LoadBackups(dir string) ([]string, error) {
	b, err := os.ReadFile(BackupPath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	if err := json.Unmarshal(b, &names); err != nil {
		return nil, fmt.Errorf("%s: %w", BackupPath(dir), err)
	}
	return names, nil
}

// SaveBackups writes the names atomically.
func SaveBackups(dir string, names []string) error {
	if err := os.MkdirAll(limitsDir(dir), 0o755); err != nil {
		return err
	}
	sort.Strings(names)
	b, err := json.Marshal(names)
	if err != nil {
		return err
	}
	tmp := BackupPath(dir) + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return replaceFile(tmp, BackupPath(dir))
}
