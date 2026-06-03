package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigMissing(t *testing.T) {
	cfg, err := LoadConfig("/nonexistent/plugins.json")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IsEnabled("any-plugin") != true {
		t.Error("expected new plugin to default to enabled")
	}
}

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plugins.json")

	cfg, _ := LoadConfig(path)

	// Enable/disable
	cfg.SetEnabled("plugin-a", true)
	cfg.SetEnabled("plugin-b", false)

	// Reload
	cfg2, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg2.IsEnabled("plugin-a") {
		t.Error("plugin-a should be enabled")
	}
	if cfg2.IsEnabled("plugin-b") {
		t.Error("plugin-b should be disabled")
	}
}

func TestEnsureExists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plugins.json")

	cfg, _ := LoadConfig(path)
	cfg.EnsureExists("new-plugin")
	cfg.Save()

	// Verify persisted
	data, _ := os.ReadFile(path)
	if len(data) == 0 {
		t.Error("expected config to be written")
	}
	if !cfg.IsEnabled("new-plugin") {
		t.Error("new plugin should be enabled")
	}
}
