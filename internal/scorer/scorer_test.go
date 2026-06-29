package scorer

import (
	"testing"

	"github.com/abuxton/overguard/internal/checks"
	"github.com/abuxton/overguard/internal/config"
)

func defaultThresholds() config.ThresholdConfig {
	return config.ThresholdConfig{Overall: 60.0, PerStage: 40.0}
}

func TestCompute_AllPass(t *testing.T) {
	results := []checks.Result{
		{CheckID: "FND-001", Stage: checks.StageFoundation, Severity: checks.SeverityHigh, Status: checks.StatusPass},
		{CheckID: "SEC-001", Stage: checks.StageSecurity, Severity: checks.SeverityCritical, Status: checks.StatusPass},
	}
	s := Compute(results, defaultThresholds())
	if s.Percentage != 100 {
		t.Errorf("expected 100%%, got %.1f%%", s.Percentage)
	}
	if !s.Passed {
		t.Error("expected overall pass")
	}
}

func TestCompute_AllFail(t *testing.T) {
	results := []checks.Result{
		{CheckID: "FND-001", Stage: checks.StageFoundation, Severity: checks.SeverityHigh, Status: checks.StatusFail},
		{CheckID: "SEC-001", Stage: checks.StageSecurity, Severity: checks.SeverityCritical, Status: checks.StatusFail},
	}
	s := Compute(results, defaultThresholds())
	if s.Percentage != 0 {
		t.Errorf("expected 0%%, got %.1f%%", s.Percentage)
	}
	if s.Passed {
		t.Error("expected overall fail")
	}
}

func TestCompute_WarnCountsHalf(t *testing.T) {
	results := []checks.Result{
		{CheckID: "FND-001", Stage: checks.StageFoundation, Severity: checks.SeverityHigh, Status: checks.StatusWarn},
	}
	s := Compute(results, defaultThresholds())
	expected := 50.0
	if s.Percentage != expected {
		t.Errorf("expected %.1f%%, got %.1f%%", expected, s.Percentage)
	}
}

func TestCompute_SkipNotCounted(t *testing.T) {
	results := []checks.Result{
		{CheckID: "FND-001", Stage: checks.StageFoundation, Severity: checks.SeverityHigh, Status: checks.StatusPass},
		{CheckID: "FND-002", Stage: checks.StageFoundation, Severity: checks.SeverityHigh, Status: checks.StatusSkip},
	}
	s := Compute(results, defaultThresholds())
	// Only 1 check contributes; it passes → 100%
	if s.Percentage != 100 {
		t.Errorf("expected 100%%, got %.1f%%", s.Percentage)
	}
}

func TestCompute_FailedStages(t *testing.T) {
	results := []checks.Result{
		{CheckID: "FND-001", Stage: checks.StageFoundation, Severity: checks.SeverityHigh, Status: checks.StatusFail},
		{CheckID: "SEC-001", Stage: checks.StageSecurity, Severity: checks.SeverityHigh, Status: checks.StatusPass},
	}
	s := Compute(results, config.ThresholdConfig{Overall: 0, PerStage: 60.0})
	failed := s.FailedStages()
	if len(failed) != 1 {
		t.Errorf("expected 1 failed stage, got %d", len(failed))
	}
	if failed[0].Stage != checks.StageFoundation {
		t.Errorf("expected foundation to fail, got %s", failed[0].Stage)
	}
}

func TestCompute_EmptyResults(t *testing.T) {
	s := Compute(nil, defaultThresholds())
	if s.Percentage != 0 {
		t.Errorf("expected 0%% for no results, got %.1f%%", s.Percentage)
	}
}

func TestSeverityWeights(t *testing.T) {
	if SeverityWeight[checks.SeverityCritical] <= SeverityWeight[checks.SeverityHigh] {
		t.Error("critical should outweigh high")
	}
	if SeverityWeight[checks.SeverityHigh] <= SeverityWeight[checks.SeverityMedium] {
		t.Error("high should outweigh medium")
	}
}
