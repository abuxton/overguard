package scanner

import (
	"testing"

	"github.com/abuxton/overguard/internal/checks"
	"github.com/abuxton/overguard/internal/config"
)

func TestRun_BasicProject(t *testing.T) {
	// Use the current repo (overguard itself) as a test project.
	// It has README.md, LICENSE, .gitignore, .pre-commit-config.yaml etc.
	result, err := Run(Options{
		RootDir: "../../../",
		Config:  config.DefaultConfig(),
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if len(result.Results) == 0 {
		t.Error("expected check results, got none")
	}
	if result.FileCount == 0 {
		t.Error("expected file count > 0")
	}
}

func TestRun_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	result, err := Run(Options{
		RootDir: dir,
		Config:  config.DefaultConfig(),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// All checks should fail or warn for an empty directory.
	for _, r := range result.Results {
		if r.Status == checks.StatusPass {
			t.Logf("unexpected pass for %s in empty dir: %s", r.CheckID, r.Message)
		}
	}
}

func TestRun_StageFilter(t *testing.T) {
	dir := t.TempDir()
	result, err := Run(Options{
		RootDir:     dir,
		Config:      config.DefaultConfig(),
		StageFilter: []checks.Stage{checks.StageFoundation},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, r := range result.Results {
		if r.Stage != checks.StageFoundation {
			t.Errorf("expected only foundation stage results, got %s for check %s", r.Stage, r.CheckID)
		}
	}
}

func TestRun_DisabledStage(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DefaultConfig()
	cfg.Stages.Security = false

	result, err := Run(Options{
		RootDir: dir,
		Config:  cfg,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, r := range result.Results {
		if r.Stage == checks.StageSecurity {
			t.Errorf("expected security stage to be skipped, but found result for %s", r.CheckID)
		}
	}
}
