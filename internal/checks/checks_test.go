package checks

import (
	"os"
	"path/filepath"
	"testing"
)

// setupTestDir creates a temporary directory tree for testing.
// files is a map of relative path → content.
func setupTestDir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
	return dir
}

func registry() *Registry {
	return NewRegistry()
}

// ─────────────────────────────────────────────────────────────────────────────
// Foundation checks
// ─────────────────────────────────────────────────────────────────────────────

func TestFoundationREADME_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{"README.md": "# Hello"})
	r := registry()
	result := r.mustFind("FND-001").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
	}
}

func TestFoundationREADME_Fail(t *testing.T) {
	dir := setupTestDir(t, map[string]string{})
	r := registry()
	result := r.mustFind("FND-001").Run(dir)
	if result.Status != StatusFail {
		t.Errorf("expected fail, got %s", result.Status)
	}
}

func TestFoundationLicense_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{"LICENSE": "MIT"})
	r := registry()
	result := r.mustFind("FND-002").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s", result.Status)
	}
}

func TestFoundationLicense_Fail(t *testing.T) {
	dir := setupTestDir(t, map[string]string{})
	r := registry()
	result := r.mustFind("FND-002").Run(dir)
	if result.Status != StatusFail {
		t.Errorf("expected fail, got %s", result.Status)
	}
}

func TestFoundationGitignore_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{".gitignore": "*.log"})
	r := registry()
	result := r.mustFind("FND-003").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s", result.Status)
	}
}

func TestFoundationSecurity_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{".github/SECURITY.md": "report bugs here"})
	r := registry()
	result := r.mustFind("FND-004").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s", result.Status)
	}
}

func TestFoundationContributing_Warn(t *testing.T) {
	dir := setupTestDir(t, map[string]string{})
	r := registry()
	result := r.mustFind("FND-005").Run(dir)
	if result.Status != StatusWarn {
		t.Errorf("expected warn, got %s", result.Status)
	}
}

func TestFoundationChangelog_Warn(t *testing.T) {
	dir := setupTestDir(t, map[string]string{})
	r := registry()
	result := r.mustFind("FND-006").Run(dir)
	if result.Status != StatusWarn {
		t.Errorf("expected warn, got %s", result.Status)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CICD checks
// ─────────────────────────────────────────────────────────────────────────────

func TestCICD_WorkflowsExist_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		".github/workflows/ci.yml": "name: CI",
	})
	r := registry()
	result := r.mustFind("CICD-001").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
	}
}

func TestCICD_WorkflowsExist_Fail(t *testing.T) {
	dir := setupTestDir(t, map[string]string{})
	r := registry()
	result := r.mustFind("CICD-001").Run(dir)
	if result.Status != StatusFail {
		t.Errorf("expected fail, got %s", result.Status)
	}
}

func TestCICD_TestsInCI_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		".github/workflows/ci.yml": "run: go test ./...",
	})
	r := registry()
	result := r.mustFind("CICD-002").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
	}
}

func TestCICD_FloatingRef_Warn(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		".github/workflows/ci.yml": "uses: actions/checkout@main",
	})
	r := registry()
	result := r.mustFind("CICD-004").Run(dir)
	if result.Status != StatusWarn {
		t.Errorf("expected warn, got %s: %s", result.Status, result.Message)
	}
}

func TestCICD_PRTemplate_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		".github/pull_request_template.md": "## Summary",
	})
	r := registry()
	result := r.mustFind("CICD-006").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s", result.Status)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Security checks
// ─────────────────────────────────────────────────────────────────────────────

func TestSecurity_Dependabot_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		".github/dependabot.yml": "version: 2",
	})
	r := registry()
	result := r.mustFind("SEC-001").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s", result.Status)
	}
}

func TestSecurity_CodeQL_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		".github/workflows/codeql.yml": "uses: github/codeql-action/analyze@v3",
	})
	r := registry()
	result := r.mustFind("SEC-002").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
	}
}

func TestSecurity_NoSecrets_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		"main.go": `package main\nfunc main() {}`,
	})
	r := registry()
	result := r.mustFind("SEC-004").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
	}
}

func TestSecurity_PreCommit_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		".pre-commit-config.yaml": "repos: []",
	})
	r := registry()
	result := r.mustFind("SEC-005").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s", result.Status)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Testing checks
// ─────────────────────────────────────────────────────────────────────────────

func TestTesting_FilesExist_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		"pkg/foo_test.go": "package pkg",
	})
	r := registry()
	result := r.mustFind("TST-001").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
	}
}

func TestTesting_FilesExist_Fail(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		"main.go": "package main",
	})
	r := registry()
	result := r.mustFind("TST-001").Run(dir)
	if result.Status != StatusFail {
		t.Errorf("expected fail, got %s", result.Status)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Dependency checks
// ─────────────────────────────────────────────────────────────────────────────

func TestDep_LockFile_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{"go.sum": ""})
	r := registry()
	result := r.mustFind("DEP-001").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s", result.Status)
	}
}

func TestDep_Manifest_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{"go.mod": "module example.com"})
	r := registry()
	result := r.mustFind("DEP-002").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s", result.Status)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Agentic checks
// ─────────────────────────────────────────────────────────────────────────────

func TestAgentic_InputValidation_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		"agent.go": `package agent
func Process(input string) error {
    if err := validate(input); err != nil {
        return err
    }
    return nil
}`,
	})
	r := registry()
	result := r.mustFind("AGT-001").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
	}
}

func TestAgentic_Timeout_Pass(t *testing.T) {
	dir := setupTestDir(t, map[string]string{
		"agent.go": `package agent
import "context"
func Call(ctx context.Context) {
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
}`,
	})
	r := registry()
	result := r.mustFind("AGT-003").Run(dir)
	if result.Status != StatusPass {
		t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Registry helpers
// ─────────────────────────────────────────────────────────────────────────────

func TestRegistry_ByStage(t *testing.T) {
	r := registry()
	checks := r.ByStage(StageFoundation)
	if len(checks) == 0 {
		t.Error("expected foundation checks")
	}
	for _, c := range checks {
		if c.Stage != StageFoundation {
			t.Errorf("expected StageFoundation, got %s", c.Stage)
		}
	}
}

func TestRegistry_AllChecksHaveIDs(t *testing.T) {
	r := registry()
	seen := map[string]bool{}
	for _, c := range r.All() {
		if c.ID == "" {
			t.Errorf("check %q has empty ID", c.Name)
		}
		if seen[c.ID] {
			t.Errorf("duplicate check ID: %s", c.ID)
		}
		seen[c.ID] = true
	}
}

func TestRegistry_AllChecksHaveRunFunc(t *testing.T) {
	r := registry()
	for _, c := range r.All() {
		if c.Run == nil {
			t.Errorf("check %s has nil Run function", c.ID)
		}
	}
}
