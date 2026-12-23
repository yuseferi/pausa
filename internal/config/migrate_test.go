package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyDataCopiesConfigAndStats(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, LegacyDirName)
	newDir := filepath.Join(root, "Ruhzeit")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "config.json"), []byte(`{"version":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "stats.ndjson"), []byte("{\"kind\":\"taken\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := MigrateLegacyData(newDir); err != nil {
		t.Fatalf("MigrateLegacyData: %v", err)
	}
	for _, name := range []string{"config.json", "stats.ndjson"} {
		got, err := os.ReadFile(filepath.Join(newDir, name))
		if err != nil {
			t.Fatalf("read migrated %s: %v", name, err)
		}
		want, _ := os.ReadFile(filepath.Join(legacy, name))
		if string(got) != string(want) {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestMigrateLegacyDataNeverOverwritesExistingFiles(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, LegacyDirName)
	newDir := filepath.Join(root, "Ruhzeit")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(newDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "config.json"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(newDir, "config.json"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := MigrateLegacyData(newDir); err != nil {
		t.Fatalf("MigrateLegacyData: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(newDir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Errorf("existing config overwritten: %q", got)
	}
	// Missing legacy stats file is ignored.
	if _, err := os.Stat(filepath.Join(newDir, "stats.ndjson")); !os.IsNotExist(err) {
		t.Errorf("stats.ndjson unexpectedly created (err=%v)", err)
	}
}

func TestMigrateLegacyDataNoLegacyDirIsNoOp(t *testing.T) {
	root := t.TempDir()
	newDir := filepath.Join(root, "Ruhzeit")
	if err := MigrateLegacyData(newDir); err != nil {
		t.Fatalf("MigrateLegacyData: %v", err)
	}
	if _, err := os.Stat(newDir); !os.IsNotExist(err) {
		t.Errorf("new data dir should not be created without legacy files (err=%v)", err)
	}
}
