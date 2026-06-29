// Package config handles loading and validating the overguard configuration file.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const DefaultConfigFile = ".overguard.yaml"

// Config holds the full overguard configuration.
type Config struct {
	// Version of the config schema.
	Version string `yaml:"version"`
	// Ignore contains patterns for files/directories to skip during scanning.
	Ignore IgnoreConfig `yaml:"ignore"`
	// Stages lists which pipeline stages to include/exclude.
	Stages StageConfig `yaml:"stages"`
	// Output controls report format.
	Output OutputConfig `yaml:"output"`
	// Thresholds sets minimum scores for passing.
	Thresholds ThresholdConfig `yaml:"thresholds"`
}

// IgnoreConfig specifies patterns to exclude from scanning.
type IgnoreConfig struct {
	Paths    []string `yaml:"paths"`
	Patterns []string `yaml:"patterns"`
}

// StageConfig allows enabling or disabling individual pipeline stages.
type StageConfig struct {
	Foundation   bool `yaml:"foundation"`
	CICD         bool `yaml:"cicd"`
	Security     bool `yaml:"security"`
	Testing      bool `yaml:"testing"`
	Dependencies bool `yaml:"dependencies"`
	Observability bool `yaml:"observability"`
	Documentation bool `yaml:"documentation"`
	Agentic      bool `yaml:"agentic"`
}

// OutputConfig controls how results are presented.
type OutputConfig struct {
	// Format can be "text", "json", or "markdown".
	Format string `yaml:"format"`
	// Verbose enables per-check detail.
	Verbose bool `yaml:"verbose"`
}

// ThresholdConfig sets the minimum passing score per stage and overall.
type ThresholdConfig struct {
	Overall      float64 `yaml:"overall"`
	PerStage     float64 `yaml:"per_stage"`
}

// DefaultConfig returns a sensible default configuration.
func DefaultConfig() *Config {
	return &Config{
		Version: "1",
		Ignore: IgnoreConfig{
			Paths:    []string{"vendor/", "node_modules/", ".git/"},
			Patterns: []string{"*.pb.go", "*.generated.go"},
		},
		Stages: StageConfig{
			Foundation:    true,
			CICD:          true,
			Security:      true,
			Testing:       true,
			Dependencies:  true,
			Observability: true,
			Documentation: true,
			Agentic:       true,
		},
		Output: OutputConfig{
			Format:  "text",
			Verbose: false,
		},
		Thresholds: ThresholdConfig{
			Overall:  60.0,
			PerStage: 40.0,
		},
	}
}

// Load reads a config file from path. If path is empty it looks for
// DefaultConfigFile in the current directory.
func Load(path string) (*Config, error) {
	if path == "" {
		path = DefaultConfigFile
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}

	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	return cfg, nil
}

// Save writes cfg to path in YAML format.
func Save(cfg *Config, path string) error {
	if path == "" {
		path = DefaultConfigFile
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshalling config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing config %s: %w", path, err)
	}
	return nil
}

// IsIgnored returns true when relPath matches any configured ignore rule.
func (c *Config) IsIgnored(relPath string) bool {
	for _, p := range c.Ignore.Paths {
		if matchPrefix(relPath, p) {
			return true
		}
	}
	for _, pattern := range c.Ignore.Patterns {
		matched, err := filepath.Match(pattern, filepath.Base(relPath))
		if err == nil && matched {
			return true
		}
	}
	return false
}

func matchPrefix(path, prefix string) bool {
	if len(prefix) == 0 {
		return false
	}
	// normalise trailing slash
	if prefix[len(prefix)-1] == '/' {
		return len(path) >= len(prefix) && path[:len(prefix)] == prefix
	}
	return path == prefix || len(path) > len(prefix) && path[:len(prefix)+1] == prefix+"/"
}
