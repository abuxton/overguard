package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Version != "1" {
		t.Errorf("expected version 1, got %s", cfg.Version)
	}
	if !cfg.Stages.Foundation {
		t.Error("expected Foundation stage enabled by default")
	}
	if cfg.Output.Format != "text" {
		t.Errorf("expected default format text, got %s", cfg.Output.Format)
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".overguard.yaml")

	cfg := DefaultConfig()
	cfg.Output.Format = "json"
	cfg.Ignore.Paths = append(cfg.Ignore.Paths, "testdata/")

	if err := Save(cfg, path); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Output.Format != "json" {
		t.Errorf("expected json format, got %s", loaded.Output.Format)
	}
	found := false
	for _, p := range loaded.Ignore.Paths {
		if p == "testdata/" {
			found = true
		}
	}
	if !found {
		t.Error("expected testdata/ in ignore paths")
	}
}

func TestLoadMissingFile(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "nonexistent.yaml"))
	if err != nil {
		t.Fatalf("expected default config for missing file, got error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil config")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".overguard.yaml")
	if err := os.WriteFile(path, []byte(":\tinvalid: yaml: ["), 0o644); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	_, err := Load(path)
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestIsIgnored(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Ignore.Paths = []string{"vendor/", "node_modules/"}
	cfg.Ignore.Patterns = []string{"*.pb.go"}

	cases := []struct {
		path    string
		ignored bool
	}{
		{"vendor/foo.go", true},
		{"node_modules/bar.js", true},
		{"src/main.go", false},
		{"pkg/foo.pb.go", true},
		{"pkg/foo.go", false},
		{"vendor", false}, // exact match without slash
	}

	for _, tc := range cases {
		if got := cfg.IsIgnored(tc.path); got != tc.ignored {
			t.Errorf("IsIgnored(%q) = %v, want %v", tc.path, got, tc.ignored)
		}
	}
}
