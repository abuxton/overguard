package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionCmd(t *testing.T) {
	root := rootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("version command failed: %v", err)
	}
	if !strings.Contains(buf.String(), "overguard") {
		t.Errorf("expected version output, got: %s", buf.String())
	}
}

func TestInitCmd_CreatesFile(t *testing.T) {
	dir := t.TempDir()
	root := rootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"init", dir})
	if err := root.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}
	cfgPath := filepath.Join(dir, ".overguard.yaml")
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		t.Error("expected .overguard.yaml to be created")
	}
}

func TestInitCmd_NoOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".overguard.yaml")
	// Pre-create the file with unique content.
	if err := os.WriteFile(cfgPath, []byte("version: custom"), 0o644); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	root := rootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"init", dir})
	if err := root.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	content, _ := os.ReadFile(cfgPath)
	if !strings.Contains(string(content), "custom") {
		t.Error("expected file to remain unchanged without --force")
	}
}

func TestInitCmd_ForceOverwrite(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".overguard.yaml")
	if err := os.WriteFile(cfgPath, []byte("version: custom"), 0o644); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	root := rootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"init", "--force", dir})
	if err := root.Execute(); err != nil {
		t.Fatalf("init --force command failed: %v", err)
	}

	content, _ := os.ReadFile(cfgPath)
	if strings.Contains(string(content), "custom") {
		t.Error("expected file to be overwritten with --force")
	}
}

func TestScanCmd_CurrentDir(t *testing.T) {
	// Point scan at the overguard repository root (two levels up from cmd/overguard)
	root := rootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"scan", "--dir", "../../", "--format", "text"})
	if err := root.Execute(); err != nil {
		t.Fatalf("scan command failed: %v", err)
	}
	if !strings.Contains(buf.String(), "overguard scan report") {
		t.Errorf("expected scan report in output, got: %s", buf.String())
	}
}

func TestScanCmd_JSONFormat(t *testing.T) {
	root := rootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"scan", "--dir", "../../", "--format", "json"})
	if err := root.Execute(); err != nil {
		t.Fatalf("scan json command failed: %v", err)
	}
	if !strings.Contains(buf.String(), `"results"`) {
		t.Errorf("expected JSON results, got: %s", buf.String())
	}
}

func TestScanCmd_MarkdownFormat(t *testing.T) {
	root := rootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"scan", "--dir", "../../", "--format", "markdown"})
	if err := root.Execute(); err != nil {
		t.Fatalf("scan markdown command failed: %v", err)
	}
	if !strings.Contains(buf.String(), "# overguard Scan Report") {
		t.Errorf("expected markdown header, got: %s", buf.String())
	}
}
