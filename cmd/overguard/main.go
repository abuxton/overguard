// overguard – agentic pipeline guardrail scanner for GitHub projects.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/abuxton/overguard/internal/config"
	"github.com/abuxton/overguard/internal/reporter"
	"github.com/abuxton/overguard/internal/scanner"
	"github.com/abuxton/overguard/internal/scorer"
)

const version = "0.1.0"

var (
	cfgFile string
	verbose bool
	format  string
	stage   string
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "overguard",
		Short: "Scan a GitHub project for agentic pipeline guardrails",
		Long: `overguard scans a project directory and scores it across eight agentic
pipeline stages: Foundation, CI/CD, Security, Testing, Dependencies,
Observability, Documentation, and Agentic Guardrails.

Run 'overguard init' in your project root to create a default configuration
file, then 'overguard scan' to evaluate your guardrails.`,
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "path to .overguard.yaml (default: ./.overguard.yaml)")
	root.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "show all check results and remediation advice")
	root.PersistentFlags().StringVarP(&format, "format", "f", "text", "output format: text, json, markdown")

	root.AddCommand(initCmd())
	root.AddCommand(scanCmd())
	root.AddCommand(versionCmd())

	return root
}

// ─────────────────────────────────────────────────────────────────────────────
// init command
// ─────────────────────────────────────────────────────────────────────────────

func initCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init [directory]",
		Short: "Create a default .overguard.yaml configuration file",
		Long: `init writes a .overguard.yaml file with sensible defaults to the current
directory (or the specified directory).

If a .overguard.yaml already exists the command exits without changes unless
--force is supplied.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}

			path := dir + "/" + config.DefaultConfigFile
			if !force {
				if _, err := os.Stat(path); err == nil {
					fmt.Fprintf(cmd.OutOrStdout(), "%s already exists – use --force to overwrite\n", path)
					return nil
				}
			}

			cfg := config.DefaultConfig()
			if err := config.Save(cfg, path); err != nil {
				return fmt.Errorf("writing config: %w", err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created %s\n", path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "overwrite existing config")
	return cmd
}

// ─────────────────────────────────────────────────────────────────────────────
// scan command
// ─────────────────────────────────────────────────────────────────────────────

func scanCmd() *cobra.Command {
	var dir string
	var failOnThreshold bool

	cmd := &cobra.Command{
		Use:   "scan [directory]",
		Short: "Scan a project directory for guardrail compliance",
		Long: `scan walks the target directory (default: current directory) and runs all
enabled guardrail checks. Results are printed and scored per stage.

Exit codes:
  0  All thresholds met
  1  One or more thresholds not met (when --fail-on-threshold is set)
  2  Fatal error`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				dir = args[0]
			}
			if dir == "" {
				var err error
				dir, err = os.Getwd()
				if err != nil {
					return fmt.Errorf("getting working directory: %w", err)
				}
			}

			cfg, err := config.Load(cfgFile)
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
			}

			// Allow format override from flag.
			if format != "" {
				cfg.Output.Format = format
			}
			if verbose {
				cfg.Output.Verbose = true
			}

			result, err := scanner.Run(scanner.Options{
				RootDir: dir,
				Config:  cfg,
			})
			if err != nil {
				return fmt.Errorf("scanning %s: %w", dir, err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Scanning %s (%d files)\n", dir, result.FileCount)

			score := scorer.Compute(result.Results, cfg.Thresholds)

			if err := reporter.Report(result.Results, score, reporter.Options{
				Format:  reporter.Format(cfg.Output.Format),
				Verbose: cfg.Output.Verbose,
				Writer:  cmd.OutOrStdout(),
			}); err != nil {
				return fmt.Errorf("reporting: %w", err)
			}

			if failOnThreshold && !score.Passed {
				os.Exit(1)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&dir, "dir", "d", "", "directory to scan (default: current directory)")
	cmd.Flags().BoolVar(&failOnThreshold, "fail-on-threshold", false, "exit 1 when thresholds are not met")

	return cmd
}

// ─────────────────────────────────────────────────────────────────────────────
// version command
// ─────────────────────────────────────────────────────────────────────────────

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print overguard version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "overguard %s\n", version)
		},
	}
}
