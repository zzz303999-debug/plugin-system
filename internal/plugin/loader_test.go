package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscover(t *testing.T) {
	// Create a temp directory with some .so files and other files
	dir := t.TempDir()

	createFile(t, filepath.Join(dir, "plugin-a.so"))
	createFile(t, filepath.Join(dir, "plugin-b.so"))
	createFile(t, filepath.Join(dir, "readme.txt"))
	createFile(t, filepath.Join(dir, "config.json"))

	files, err := Discover(dir)
	if err != nil {
		t.Fatalf("Discover() error: %v", err)
	}

	if len(files) != 2 {
		t.Fatalf("expected 2 .so files, got %d: %v", len(files), files)
	}
	if files[0] != "plugin-a.so" {
		t.Errorf("expected plugin-a.so first, got %s", files[0])
	}
	if files[1] != "plugin-b.so" {
		t.Errorf("expected plugin-b.so second, got %s", files[1])
	}
}

func TestDiscoverEmptyDir(t *testing.T) {
	dir := t.TempDir()
	files, err := Discover(dir)
	if err != nil {
		t.Fatalf("Discover() error: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("expected 0 files, got %d", len(files))
	}
}

func TestDiscoverMissingDir(t *testing.T) {
	_, err := Discover("/nonexistent/path")
	if err == nil {
		t.Error("expected error for missing directory")
	}
}

func createFile(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("dummy"), 0644); err != nil {
		t.Fatalf("create test file: %v", err)
	}
}
