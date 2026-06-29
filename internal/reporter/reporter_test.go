package reporter

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/abuxton/overguard/internal/checks"
	"github.com/abuxton/overguard/internal/config"
	"github.com/abuxton/overguard/internal/scorer"
)

func sampleResults() []checks.Result {
	return []checks.Result{
		{CheckID: "FND-001", Name: "README exists", Stage: checks.StageFoundation, Severity: checks.SeverityHigh, Status: checks.StatusPass, Message: "README.md found"},
		{CheckID: "FND-002", Name: "LICENSE exists", Stage: checks.StageFoundation, Severity: checks.SeverityHigh, Status: checks.StatusFail, Message: "No LICENSE", Remediation: "Add a LICENSE file"},
		{CheckID: "SEC-001", Name: "Dependabot configured", Stage: checks.StageSecurity, Severity: checks.SeverityHigh, Status: checks.StatusWarn, Message: "No dependabot"},
	}
}

func sampleScore() *scorer.Score {
	return scorer.Compute(sampleResults(), config.ThresholdConfig{Overall: 60, PerStage: 40})
}

func TestWriteText(t *testing.T) {
	var buf bytes.Buffer
	err := Report(sampleResults(), sampleScore(), Options{
		Format: FormatText,
		Writer: &buf,
	})
	if err != nil {
		t.Fatalf("Report text failed: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "overguard scan report") {
		t.Error("expected report header in text output")
	}
	if !strings.Contains(out, "FND-002") {
		t.Error("expected failing check ID in text output")
	}
}

func TestWriteText_Verbose(t *testing.T) {
	var buf bytes.Buffer
	err := Report(sampleResults(), sampleScore(), Options{
		Format:  FormatText,
		Verbose: true,
		Writer:  &buf,
	})
	if err != nil {
		t.Fatalf("Report text verbose failed: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "README.md found") {
		t.Error("expected verbose message in output")
	}
}

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	err := Report(sampleResults(), sampleScore(), Options{
		Format: FormatJSON,
		Writer: &buf,
	})
	if err != nil {
		t.Fatalf("Report JSON failed: %v", err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if _, ok := out["results"]; !ok {
		t.Error("expected 'results' key in JSON output")
	}
	if _, ok := out["score"]; !ok {
		t.Error("expected 'score' key in JSON output")
	}
}

func TestWriteMarkdown(t *testing.T) {
	var buf bytes.Buffer
	err := Report(sampleResults(), sampleScore(), Options{
		Format: FormatMarkdown,
		Writer: &buf,
	})
	if err != nil {
		t.Fatalf("Report markdown failed: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "# overguard Scan Report") {
		t.Error("expected markdown header")
	}
	if !strings.Contains(out, "| `FND-001`") {
		t.Error("expected check ID in markdown table")
	}
}

func TestGroupByStage(t *testing.T) {
	results := sampleResults()
	groups := groupByStage(results)
	if len(groups[checks.StageFoundation]) != 2 {
		t.Errorf("expected 2 foundation results, got %d", len(groups[checks.StageFoundation]))
	}
	if len(groups[checks.StageSecurity]) != 1 {
		t.Errorf("expected 1 security result, got %d", len(groups[checks.StageSecurity]))
	}
}

func TestSortedStages(t *testing.T) {
	byStage := map[checks.Stage][]checks.Result{
		checks.StageSecurity:   {},
		checks.StageFoundation: {},
		checks.StageCICD:       {},
	}
	sorted := sortedStages(byStage)
	// Foundation should come before CICD should come before Security in predefined order.
	pos := func(s checks.Stage) int {
		for i, st := range sorted {
			if st == s {
				return i
			}
		}
		return -1
	}
	if pos(checks.StageFoundation) >= pos(checks.StageCICD) {
		t.Error("expected foundation before cicd")
	}
	if pos(checks.StageCICD) >= pos(checks.StageSecurity) {
		t.Error("expected cicd before security")
	}
}
