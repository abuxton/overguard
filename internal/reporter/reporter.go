// Package reporter formats and outputs scan results.
package reporter

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/abuxton/overguard/internal/checks"
	"github.com/abuxton/overguard/internal/scorer"
)

// Format enumerates supported output formats.
type Format string

const (
	FormatText     Format = "text"
	FormatJSON     Format = "json"
	FormatMarkdown Format = "markdown"
)

// Options configures reporter output.
type Options struct {
	Format  Format
	Verbose bool
	Writer  io.Writer
}

// Report writes formatted scan results and score to opts.Writer.
func Report(results []checks.Result, score *scorer.Score, opts Options) error {
	switch opts.Format {
	case FormatJSON:
		return writeJSON(results, score, opts.Writer)
	case FormatMarkdown:
		return writeMarkdown(results, score, opts.Writer, opts.Verbose)
	default:
		return writeText(results, score, opts.Writer, opts.Verbose)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Text format
// ─────────────────────────────────────────────────────────────────────────────

func writeText(results []checks.Result, score *scorer.Score, w io.Writer, verbose bool) error {
	fmt.Fprintln(w, "\n╔══════════════════════════════════════╗")
	fmt.Fprintln(w, "║        overguard scan report         ║")
	fmt.Fprintln(w, "╚══════════════════════════════════════╝")

	byStage := groupByStage(results)
	stages := sortedStages(byStage)

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, stage := range stages {
		stageResults := byStage[stage]
		ss := score.Stages[stage]
		passed := "✓"
		if ss != nil && !ss.Passed {
			passed = "✗"
		}
		pct := 0.0
		if ss != nil {
			pct = ss.Percentage
		}
		fmt.Fprintf(w, "\n── Stage: %-20s %s  %.0f%%\n", stageLabel(stage), passed, pct)
		for _, r := range stageResults {
			icon := statusIcon(r.Status)
			if verbose || r.Status != checks.StatusPass {
				fmt.Fprintf(tw, "   %s  [%s]\t%-10s\t%s\n", icon, r.CheckID, r.Severity, r.Name)
				if verbose && r.Message != "" {
					fmt.Fprintf(tw, "      \t\t%s\n", r.Message)
				}
				if r.Status == checks.StatusFail && r.Remediation != "" {
					fmt.Fprintf(tw, "      \t\t→ %s\n", r.Remediation)
				}
			}
		}
	}
	_ = tw.Flush()

	overallIcon := "✓"
	if !score.Passed {
		overallIcon = "✗"
	}

	fmt.Fprintf(w, "\n══════════════════════════════════════\n")
	fmt.Fprintf(w, "  Overall score: %.0f / %.0f  (%.0f%%)  %s\n",
		score.Overall, score.MaxPossible, score.Percentage, overallIcon)
	fmt.Fprintf(w, "══════════════════════════════════════\n")

	if !score.Passed {
		fmt.Fprintln(w, "\n  ⚠  One or more guardrail thresholds were not met.")
		fmt.Fprintln(w, "     Run with --verbose for remediation advice.")
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// JSON format
// ─────────────────────────────────────────────────────────────────────────────

type jsonOutput struct {
	Results  []checks.Result        `json:"results"`
	Score    jsonScore              `json:"score"`
}

type jsonScore struct {
	Overall    float64                       `json:"overall"`
	MaxPossible float64                      `json:"max_possible"`
	Percentage float64                       `json:"percentage"`
	Passed     bool                          `json:"passed"`
	Stages     map[checks.Stage]jsonStageScore `json:"stages"`
}

type jsonStageScore struct {
	Pass       int     `json:"pass"`
	Fail       int     `json:"fail"`
	Warn       int     `json:"warn"`
	Skip       int     `json:"skip"`
	Percentage float64 `json:"percentage"`
	Passed     bool    `json:"passed"`
}

func writeJSON(results []checks.Result, score *scorer.Score, w io.Writer) error {
	stages := make(map[checks.Stage]jsonStageScore)
	for stage, ss := range score.Stages {
		stages[stage] = jsonStageScore{
			Pass:       ss.Pass,
			Fail:       ss.Fail,
			Warn:       ss.Warn,
			Skip:       ss.Skip,
			Percentage: ss.Percentage,
			Passed:     ss.Passed,
		}
	}
	out := jsonOutput{
		Results: results,
		Score: jsonScore{
			Overall:     score.Overall,
			MaxPossible: score.MaxPossible,
			Percentage:  score.Percentage,
			Passed:      score.Passed,
			Stages:      stages,
		},
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// ─────────────────────────────────────────────────────────────────────────────
// Markdown format
// ─────────────────────────────────────────────────────────────────────────────

func writeMarkdown(results []checks.Result, score *scorer.Score, w io.Writer, verbose bool) error {
	fmt.Fprintln(w, "# overguard Scan Report")
	fmt.Fprintln(w)

	badge := "🟢 PASS"
	if !score.Passed {
		badge = "🔴 FAIL"
	}
	fmt.Fprintf(w, "**Overall Score:** %.0f%% %s\n\n", score.Percentage, badge)
	fmt.Fprintln(w, "## Results by Stage")
	fmt.Fprintln(w)

	byStage := groupByStage(results)
	stages := sortedStages(byStage)

	for _, stage := range stages {
		stageResults := byStage[stage]
		ss := score.Stages[stage]
		pct := 0.0
		if ss != nil {
			pct = ss.Percentage
		}
		stageBadge := "✅"
		if ss != nil && !ss.Passed {
			stageBadge = "❌"
		}
		fmt.Fprintf(w, "### %s %s — %.0f%%\n\n", stageBadge, stageLabel(stage), pct)
		fmt.Fprintln(w, "| ID | Status | Severity | Check |")
		fmt.Fprintln(w, "|---|---|---|---|")
		for _, r := range stageResults {
			fmt.Fprintf(w, "| `%s` | %s | %s | %s |\n",
				r.CheckID, statusIcon(r.Status), r.Severity, r.Name)
		}
		if verbose {
			for _, r := range stageResults {
				if r.Status != checks.StatusPass && r.Remediation != "" {
					fmt.Fprintf(w, "\n> **%s** – %s\n", r.CheckID, r.Remediation)
				}
			}
		}
		fmt.Fprintln(w)
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

func groupByStage(results []checks.Result) map[checks.Stage][]checks.Result {
	m := make(map[checks.Stage][]checks.Result)
	for _, r := range results {
		m[r.Stage] = append(m[r.Stage], r)
	}
	return m
}

func sortedStages(m map[checks.Stage][]checks.Result) []checks.Stage {
	order := []checks.Stage{
		checks.StageFoundation,
		checks.StageCICD,
		checks.StageSecurity,
		checks.StageTesting,
		checks.StageDependencies,
		checks.StageObservability,
		checks.StageDocumentation,
		checks.StageAgentic,
	}
	var out []checks.Stage
	seen := map[checks.Stage]bool{}
	for _, s := range order {
		if _, ok := m[s]; ok {
			out = append(out, s)
			seen[s] = true
		}
	}
	// Append any stages not in the predefined order (future-proofing).
	extras := make([]checks.Stage, 0)
	for s := range m {
		if !seen[s] {
			extras = append(extras, s)
		}
	}
	sort.Slice(extras, func(i, j int) bool { return string(extras[i]) < string(extras[j]) })
	return append(out, extras...)
}

func statusIcon(s checks.Status) string {
	switch s {
	case checks.StatusPass:
		return "✅"
	case checks.StatusFail:
		return "❌"
	case checks.StatusWarn:
		return "⚠️"
	case checks.StatusSkip:
		return "⏭️"
	default:
		return "?"
	}
}

func stageLabel(s checks.Stage) string {
	labels := map[checks.Stage]string{
		checks.StageFoundation:    "Foundation",
		checks.StageCICD:          "CI/CD Pipeline",
		checks.StageSecurity:      "Security",
		checks.StageTesting:       "Testing",
		checks.StageDependencies:  "Dependencies",
		checks.StageObservability: "Observability",
		checks.StageDocumentation: "Documentation",
		checks.StageAgentic:       "Agentic Guardrails",
	}
	if l, ok := labels[s]; ok {
		return l
	}
	return strings.Title(string(s)) //nolint:staticcheck
}
