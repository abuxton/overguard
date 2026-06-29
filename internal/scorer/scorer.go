// Package scorer computes pass/fail/warn scores from scan results.
package scorer

import (
	"github.com/abuxton/overguard/internal/checks"
	"github.com/abuxton/overguard/internal/config"
)

// SeverityWeight maps severity levels to numeric weights.
var SeverityWeight = map[checks.Severity]float64{
	checks.SeverityCritical: 4.0,
	checks.SeverityHigh:     3.0,
	checks.SeverityMedium:   2.0,
	checks.SeverityLow:      1.0,
	checks.SeverityInfo:     0.5,
}

// StageScore holds scoring details for one pipeline stage.
type StageScore struct {
	Stage        checks.Stage
	Pass         int
	Fail         int
	Warn         int
	Skip         int
	Total        int
	WeightedScore float64
	MaxScore      float64
	Percentage    float64
	Passed       bool // true if Percentage >= threshold
}

// Score holds the overall scoring result for a scan.
type Score struct {
	Stages     map[checks.Stage]*StageScore
	Overall    float64
	MaxPossible float64
	Percentage float64
	Passed     bool
	Thresholds config.ThresholdConfig
}

// Compute calculates scores from a slice of check results.
func Compute(results []checks.Result, thresholds config.ThresholdConfig) *Score {
	s := &Score{
		Stages:     make(map[checks.Stage]*StageScore),
		Thresholds: thresholds,
	}

	for _, r := range results {
		st := s.stageScore(r.Stage)
		st.Total++

		w := SeverityWeight[r.Severity]
		st.MaxScore += w

		switch r.Status {
		case checks.StatusPass:
			st.Pass++
			st.WeightedScore += w
		case checks.StatusFail:
			st.Fail++
		case checks.StatusWarn:
			st.Warn++
			st.WeightedScore += w * 0.5
		case checks.StatusSkip:
			st.Skip++
			st.MaxScore -= w // skipped checks don't count against the score
		}
	}

	// Calculate percentages.
	for _, st := range s.Stages {
		if st.MaxScore > 0 {
			st.Percentage = (st.WeightedScore / st.MaxScore) * 100
		}
		st.Passed = st.Percentage >= thresholds.PerStage
		s.Overall += st.WeightedScore
		s.MaxPossible += st.MaxScore
	}

	if s.MaxPossible > 0 {
		s.Percentage = (s.Overall / s.MaxPossible) * 100
	}
	s.Passed = s.Percentage >= thresholds.Overall

	return s
}

// stageScore returns (creating if needed) the StageScore for stage s.
func (sc *Score) stageScore(stage checks.Stage) *StageScore {
	if _, ok := sc.Stages[stage]; !ok {
		sc.Stages[stage] = &StageScore{Stage: stage}
	}
	return sc.Stages[stage]
}

// FailedStages returns stages that did not meet the per-stage threshold.
func (s *Score) FailedStages() []*StageScore {
	var out []*StageScore
	for _, st := range s.Stages {
		if !st.Passed {
			out = append(out, st)
		}
	}
	return out
}
