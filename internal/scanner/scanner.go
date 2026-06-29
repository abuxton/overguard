// Package scanner walks a project directory and executes guardrail checks.
package scanner

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/abuxton/overguard/internal/checks"
	"github.com/abuxton/overguard/internal/config"
)

// Options controls scanner behaviour.
type Options struct {
	RootDir    string
	Config     *config.Config
	StageFilter []checks.Stage // empty = all stages
}

// ScanResult aggregates all check results from a scan run.
type ScanResult struct {
	RootDir string
	Results []checks.Result
	// FileCount is the number of non-ignored files walked.
	FileCount int
}

// Run executes all enabled checks against opts.RootDir and returns a ScanResult.
func Run(opts Options) (*ScanResult, error) {
	if opts.RootDir == "" {
		opts.RootDir = "."
	}
	if opts.Config == nil {
		opts.Config = config.DefaultConfig()
	}

	registry := checks.NewRegistry()

	// Determine which checks to run based on stage config and filter.
	var toRun []*checks.Check
	for _, c := range registry.All() {
		if !stageEnabled(opts.Config, c.Stage) {
			continue
		}
		if len(opts.StageFilter) > 0 && !stageInFilter(c.Stage, opts.StageFilter) {
			continue
		}
		toRun = append(toRun, c)
	}

	// Count non-ignored files for info.
	fileCount, err := countFiles(opts.RootDir, opts.Config)
	if err != nil {
		return nil, fmt.Errorf("walking %s: %w", opts.RootDir, err)
	}

	// Execute checks.
	results := make([]checks.Result, 0, len(toRun))
	for _, c := range toRun {
		results = append(results, c.Run(opts.RootDir))
	}

	return &ScanResult{
		RootDir:   opts.RootDir,
		Results:   results,
		FileCount: fileCount,
	}, nil
}

// stageEnabled returns true if the stage is enabled in cfg.
func stageEnabled(cfg *config.Config, s checks.Stage) bool {
	switch s {
	case checks.StageFoundation:
		return cfg.Stages.Foundation
	case checks.StageCICD:
		return cfg.Stages.CICD
	case checks.StageSecurity:
		return cfg.Stages.Security
	case checks.StageTesting:
		return cfg.Stages.Testing
	case checks.StageDependencies:
		return cfg.Stages.Dependencies
	case checks.StageObservability:
		return cfg.Stages.Observability
	case checks.StageDocumentation:
		return cfg.Stages.Documentation
	case checks.StageAgentic:
		return cfg.Stages.Agentic
	default:
		return true
	}
}

// stageInFilter returns true if s is present in the filter list.
func stageInFilter(s checks.Stage, filter []checks.Stage) bool {
	for _, f := range filter {
		if f == s {
			return true
		}
	}
	return false
}

// countFiles walks rootDir and returns the count of non-ignored, non-directory files.
func countFiles(rootDir string, cfg *config.Config) (int, error) {
	count := 0
	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		rel, _ := filepath.Rel(rootDir, path)
		if d.IsDir() {
			if strings.HasPrefix(rel, ".git") || cfg.IsIgnored(rel+"/") {
				return filepath.SkipDir
			}
			return nil
		}
		if !cfg.IsIgnored(rel) {
			count++
		}
		return nil
	})
	return count, err
}
