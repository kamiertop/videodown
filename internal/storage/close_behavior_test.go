package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClosePreferencePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "videodown.db")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	enabled, configured, err := store.CloseToTray()
	if err != nil || configured || !enabled {
		t.Fatalf("missing choice: %v %v %v", enabled, configured, err)
	}
	if err := store.SetCloseToTray(false); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	enabled, configured, err = store.CloseToTray()
	if err != nil || !configured || enabled {
		t.Fatalf("saved false lost after reopening: %v %v %v", enabled, configured, err)
	}
	snapshot := store.Config()
	snapshot.App.CloseAction = CloseActionTray
	if enabled, configured, err := store.CloseToTray(); err != nil || !configured || enabled {
		t.Fatal("snapshot mutation changed persisted preference")
	}
}

func TestClosePreferenceFromConfig(t *testing.T) {
	for _, tc := range []struct {
		name       string
		line       string
		enabled    bool
		configured bool
	}{
		{name: "missing", enabled: true},
		{name: "unset", line: "close_to_tray = 0\n", enabled: true},
		{name: "exit", line: "close_to_tray = 1\n", configured: true},
		{name: "tray", line: "close_to_tray = 2\n", enabled: true, configured: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.toml")
			if err := os.WriteFile(path, []byte("[app]\ntheme = \"dark\"\n"+tc.line), 0o600); err != nil {
				t.Fatal(err)
			}
			store, err := Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			if enabled, configured, err := store.CloseToTray(); err != nil || enabled != tc.enabled || configured != tc.configured {
				t.Fatalf("CloseToTray() = %t, %t, %v; want %t, %t, nil", enabled, configured, err, tc.enabled, tc.configured)
			}
		})
	}
}

func TestClosePreferenceMigratesBoolean(t *testing.T) {
	for value, saved := range map[string]string{"false": "1", "true": "2"} {
		t.Run(value, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.toml")
			if err := os.WriteFile(path, []byte("[app]\nclose_to_tray = "+value+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			store, err := Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.UpdateConfig(func(c *Config) error {
				c.App.Theme = "dark"
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), "close_to_tray = "+saved+"\n") {
				t.Fatalf("expected %s to be saved as %s", value, saved)
			}
		})
	}
}
