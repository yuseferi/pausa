package config

import (
	"os"
	"path/filepath"
)

// LegacyDirName is the application-data directory used before the Ruhzeit
// rename. It is only referenced by the one-time migration below.
const LegacyDirName = "Pausa"

// LegacyFileNames are the user data files moved forward by MigrateLegacyData.
var LegacyFileNames = []string{"config.json", "stats.ndjson"}

// MigrateLegacyData copies legacy data from the old Pausa application-data
// directory (a sibling of newDir) into newDir when a destination file does
// not already exist. It never overwrites existing data and silently ignores
// missing legacy files, so calling it on every launch is safe.
func MigrateLegacyData(newDir string) error {
	if newDir == "" {
		return nil
	}
	legacyDir := filepath.Join(filepath.Dir(newDir), LegacyDirName)
	if legacyDir == newDir {
		return nil
	}

	for _, name := range LegacyFileNames {
		dst := filepath.Join(newDir, name)
		if _, err := os.Stat(dst); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}

		src := filepath.Join(legacyDir, name)
		data, err := os.ReadFile(src)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		if err := os.MkdirAll(newDir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
