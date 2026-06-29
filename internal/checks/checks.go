// Package checks defines the check framework and all guardrail checks
// organised by agentic pipeline stage.
package checks

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Severity indicates how serious a failed check is.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

// Stage represents an agentic pipeline stage.
type Stage string

const (
	StageFoundation    Stage = "foundation"
	StageCICD          Stage = "cicd"
	StageSecurity      Stage = "security"
	StageTesting       Stage = "testing"
	StageDependencies  Stage = "dependencies"
	StageObservability Stage = "observability"
	StageDocumentation Stage = "documentation"
	StageAgentic       Stage = "agentic"
)

// Status is the result of a single check.
type Status string

const (
	StatusPass Status = "pass"
	StatusFail Status = "fail"
	StatusWarn Status = "warn"
	StatusSkip Status = "skip"
)

// Result holds the outcome of one check.
type Result struct {
	CheckID     string
	Name        string
	Description string
	Stage       Stage
	Severity    Severity
	Status      Status
	Message     string
	Remediation string
}

// Check is a single guardrail check.
type Check struct {
	ID          string
	Name        string
	Description string
	Stage       Stage
	Severity    Severity
	// Run executes the check against rootDir and returns a Result.
	Run func(rootDir string) Result
}

// Registry holds all registered checks.
type Registry struct {
	checks []*Check
}

// NewRegistry creates a Registry with all built-in checks registered.
func NewRegistry() *Registry {
	r := &Registry{}
	r.registerAll()
	return r
}

// All returns every registered check.
func (r *Registry) All() []*Check {
	return r.checks
}

// ByStage returns checks for a given stage.
func (r *Registry) ByStage(s Stage) []*Check {
	var out []*Check
	for _, c := range r.checks {
		if c.Stage == s {
			out = append(out, c)
		}
	}
	return out
}

func (r *Registry) register(c *Check) {
	r.checks = append(r.checks, c)
}

// registerAll wires up every built-in check.
func (r *Registry) registerAll() {
	r.registerFoundationChecks()
	r.registerCICDChecks()
	r.registerSecurityChecks()
	r.registerTestingChecks()
	r.registerDependencyChecks()
	r.registerObservabilityChecks()
	r.registerDocumentationChecks()
	r.registerAgenticChecks()
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

// fileExists returns true when path is a regular file under rootDir.
func fileExists(rootDir, rel string) bool {
	info, err := os.Stat(filepath.Join(rootDir, rel))
	return err == nil && !info.IsDir()
}

// dirExists returns true when path is a directory under rootDir.
func dirExists(rootDir, rel string) bool {
	info, err := os.Stat(filepath.Join(rootDir, rel))
	return err == nil && info.IsDir()
}

// fileContains returns true when the file at rootDir/rel contains substr.
func fileContains(rootDir, rel, substr string) bool {
	data, err := os.ReadFile(filepath.Join(rootDir, rel))
	if err != nil {
		return false
	}
	return strings.Contains(string(data), substr)
}

// anyFileInDir returns true when any file under rootDir/dir satisfies pred.
func anyFileInDir(rootDir, dir string, pred func(name string) bool) bool {
	base := filepath.Join(rootDir, dir)
	found := false
	_ = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if !d.IsDir() && pred(d.Name()) {
			found = true
		}
		return nil
	})
	return found
}

// globMatch reports whether any file matching glob pattern exists under root.
func globMatch(rootDir, pattern string) bool {
	matches, err := filepath.Glob(filepath.Join(rootDir, pattern))
	return err == nil && len(matches) > 0
}

// walkContains returns true when any file under rootDir/dir contains substr
// (searched recursively, skipping dirs).
func walkContains(rootDir, dir, substr string) bool {
	base := filepath.Join(rootDir, dir)
	found := false
	_ = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found || d.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), substr) {
			found = true
		}
		return nil
	})
	return found
}

// passResult constructs a passing Result for a check.
func passResult(c *Check, msg string) Result {
	return Result{
		CheckID:     c.ID,
		Name:        c.Name,
		Description: c.Description,
		Stage:       c.Stage,
		Severity:    c.Severity,
		Status:      StatusPass,
		Message:     msg,
	}
}

// failResult constructs a failing Result for a check.
func failResult(c *Check, msg, remediation string) Result {
	return Result{
		CheckID:     c.ID,
		Name:        c.Name,
		Description: c.Description,
		Stage:       c.Stage,
		Severity:    c.Severity,
		Status:      StatusFail,
		Message:     msg,
		Remediation: remediation,
	}
}

// warnResult constructs a warning Result for a check.
func warnResult(c *Check, msg, remediation string) Result {
	return Result{
		CheckID:     c.ID,
		Name:        c.Name,
		Description: c.Description,
		Stage:       c.Stage,
		Severity:    c.Severity,
		Status:      StatusWarn,
		Message:     msg,
		Remediation: remediation,
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 1 – Foundation
// ─────────────────────────────────────────────────────────────────────────────

func (r *Registry) registerFoundationChecks() {
	r.register(&Check{
		ID:          "FND-001",
		Name:        "README exists",
		Description: "A README file provides the entry-point documentation for the project.",
		Stage:       StageFoundation,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("FND-001")
			for _, name := range []string{"README.md", "README.rst", "README.txt", "README"} {
				if fileExists(rootDir, name) {
					return passResult(c, fmt.Sprintf("%s found", name))
				}
			}
			return failResult(c, "No README file found",
				"Add a README.md describing the project purpose, installation, and usage.")
		},
	})

	r.register(&Check{
		ID:          "FND-002",
		Name:        "LICENSE exists",
		Description: "A LICENSE file declares the project's open-source licence.",
		Stage:       StageFoundation,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("FND-002")
			for _, name := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "LICENCE"} {
				if fileExists(rootDir, name) {
					return passResult(c, fmt.Sprintf("%s found", name))
				}
			}
			return failResult(c, "No LICENSE file found",
				"Add a LICENSE file. GitHub can help: https://choosealicense.com/")
		},
	})

	r.register(&Check{
		ID:          "FND-003",
		Name:        ".gitignore exists",
		Description: "A .gitignore prevents generated and secret files from being committed.",
		Stage:       StageFoundation,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("FND-003")
			if fileExists(rootDir, ".gitignore") {
				return passResult(c, ".gitignore found")
			}
			return failResult(c, "No .gitignore file found",
				"Add a .gitignore. Generate one at https://gitignore.io/")
		},
	})

	r.register(&Check{
		ID:          "FND-004",
		Name:        "SECURITY policy exists",
		Description: "A SECURITY.md or .github/SECURITY.md documents how to report vulnerabilities.",
		Stage:       StageFoundation,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("FND-004")
			for _, p := range []string{"SECURITY.md", ".github/SECURITY.md", "docs/SECURITY.md"} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return failResult(c, "No SECURITY.md found",
				"Create a SECURITY.md with a vulnerability disclosure policy.")
		},
	})

	r.register(&Check{
		ID:          "FND-005",
		Name:        "CONTRIBUTING guide exists",
		Description: "A CONTRIBUTING file guides external contributors.",
		Stage:       StageFoundation,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("FND-005")
			for _, p := range []string{"CONTRIBUTING.md", ".github/CONTRIBUTING.md", "CONTRIBUTING"} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return warnResult(c, "No CONTRIBUTING file found",
				"Add a CONTRIBUTING.md to help new contributors get started.")
		},
	})

	r.register(&Check{
		ID:          "FND-006",
		Name:        "CHANGELOG or release notes exist",
		Description: "A CHANGELOG tracks project changes over time.",
		Stage:       StageFoundation,
		Severity:    SeverityLow,
		Run: func(rootDir string) Result {
			c := r.mustFind("FND-006")
			for _, p := range []string{"CHANGELOG.md", "CHANGELOG", "HISTORY.md", "RELEASES.md"} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return warnResult(c, "No CHANGELOG found",
				"Add a CHANGELOG.md to communicate changes to users.")
		},
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 2 – CI/CD Pipeline
// ─────────────────────────────────────────────────────────────────────────────

func (r *Registry) registerCICDChecks() {
	r.register(&Check{
		ID:          "CICD-001",
		Name:        "GitHub Actions workflows exist",
		Description: "GitHub Actions workflows automate build, test, and deploy steps.",
		Stage:       StageCICD,
		Severity:    SeverityCritical,
		Run: func(rootDir string) Result {
			c := r.mustFind("CICD-001")
			if dirExists(rootDir, ".github/workflows") {
				if anyFileInDir(rootDir, ".github/workflows", func(name string) bool {
					return strings.HasSuffix(name, ".yml") || strings.HasSuffix(name, ".yaml")
				}) {
					return passResult(c, ".github/workflows contains workflow files")
				}
			}
			return failResult(c, "No GitHub Actions workflow files found",
				"Create workflow YAML files in .github/workflows/.")
		},
	})

	r.register(&Check{
		ID:          "CICD-002",
		Name:        "CI workflow runs tests",
		Description: "The CI pipeline should execute the test suite.",
		Stage:       StageCICD,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("CICD-002")
			for _, term := range []string{"go test", "npm test", "pytest", "rspec", "mvn test", "cargo test", "make test"} {
				if walkContains(rootDir, ".github/workflows", term) {
					return passResult(c, fmt.Sprintf("Found test command (%q) in workflows", term))
				}
			}
			return failResult(c, "No test execution found in CI workflows",
				"Add a test step to your CI workflow.")
		},
	})

	r.register(&Check{
		ID:          "CICD-003",
		Name:        "CI workflow runs linting",
		Description: "Linting in CI enforces code quality standards.",
		Stage:       StageCICD,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("CICD-003")
			for _, term := range []string{"golangci-lint", "eslint", "flake8", "rubocop", "clippy", "pre-commit", "lint"} {
				if walkContains(rootDir, ".github/workflows", term) {
					return passResult(c, fmt.Sprintf("Found linting (%q) in workflows", term))
				}
			}
			return warnResult(c, "No linting step found in CI workflows",
				"Add a linting step (e.g. golangci-lint, eslint) to your CI workflow.")
		},
	})

	r.register(&Check{
		ID:          "CICD-004",
		Name:        "Workflow uses pinned action versions",
		Description: "Pinning action versions (by SHA or tag) prevents supply-chain attacks.",
		Stage:       StageCICD,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("CICD-004")
			// Look for uses: owner/action@vX.Y.Z or SHA pattern; warn if @main or @master
			if walkContains(rootDir, ".github/workflows", "@main") ||
				walkContains(rootDir, ".github/workflows", "@master") {
				return warnResult(c, "One or more actions use @main or @master (floating ref)",
					"Pin actions to a specific tag (e.g. @v3) or a commit SHA.")
			}
			if dirExists(rootDir, ".github/workflows") {
				return passResult(c, "No floating action refs detected")
			}
			return Result{CheckID: c.ID, Name: c.Name, Stage: c.Stage, Severity: c.Severity, Status: StatusSkip, Message: "No workflows found"}
		},
	})

	r.register(&Check{
		ID:          "CICD-005",
		Name:        "Release / publish workflow exists",
		Description: "An automated release workflow ensures consistent delivery.",
		Stage:       StageCICD,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("CICD-005")
			for _, term := range []string{"release", "publish", "goreleaser", "semantic-release"} {
				if walkContains(rootDir, ".github/workflows", term) {
					return passResult(c, fmt.Sprintf("Found release term (%q) in workflows", term))
				}
			}
			return warnResult(c, "No release workflow found",
				"Add a release workflow (e.g. using goreleaser or GitHub Releases).")
		},
	})

	r.register(&Check{
		ID:          "CICD-006",
		Name:        "PR template exists",
		Description: "A PR template standardises information in pull requests.",
		Stage:       StageCICD,
		Severity:    SeverityLow,
		Run: func(rootDir string) Result {
			c := r.mustFind("CICD-006")
			for _, p := range []string{".github/pull_request_template.md", ".github/PULL_REQUEST_TEMPLATE.md"} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			if dirExists(rootDir, ".github/PULL_REQUEST_TEMPLATE") {
				return passResult(c, ".github/PULL_REQUEST_TEMPLATE/ directory found")
			}
			return warnResult(c, "No pull request template found",
				"Add .github/pull_request_template.md to guide contributors.")
		},
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 3 – Security
// ─────────────────────────────────────────────────────────────────────────────

func (r *Registry) registerSecurityChecks() {
	r.register(&Check{
		ID:          "SEC-001",
		Name:        "Dependabot / Renovate configured",
		Description: "Automated dependency updates guard against known vulnerabilities.",
		Stage:       StageSecurity,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("SEC-001")
			for _, p := range []string{
				".github/dependabot.yml",
				".github/dependabot.yaml",
				".github/renovate.json",
				"renovate.json",
				".renovaterc",
				".renovaterc.json",
			} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return failResult(c, "No dependency update automation found",
				"Add .github/dependabot.yml or a Renovate config to automate dependency updates.")
		},
	})

	r.register(&Check{
		ID:          "SEC-002",
		Name:        "Code scanning (CodeQL or equivalent) configured",
		Description: "Static analysis scans guard against code-level vulnerabilities.",
		Stage:       StageSecurity,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("SEC-002")
			for _, term := range []string{"codeql", "CodeQL", "snyk", "semgrep", "sonarcloud", "trivy"} {
				if walkContains(rootDir, ".github/workflows", term) {
					return passResult(c, fmt.Sprintf("Found security scanning (%q) in workflows", term))
				}
			}
			return failResult(c, "No code scanning configuration found",
				"Enable GitHub Code Scanning (CodeQL) via .github/workflows/codeql.yml.")
		},
	})

	r.register(&Check{
		ID:          "SEC-003",
		Name:        "CODEOWNERS file exists",
		Description: "CODEOWNERS ensures the right teams review sensitive changes.",
		Stage:       StageSecurity,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("SEC-003")
			for _, p := range []string{"CODEOWNERS", ".github/CODEOWNERS", "docs/CODEOWNERS"} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return warnResult(c, "No CODEOWNERS file found",
				"Add a CODEOWNERS file to enforce code ownership and mandatory reviews.")
		},
	})

	r.register(&Check{
		ID:          "SEC-004",
		Name:        "No hardcoded secrets patterns detected",
		Description: "Secrets committed in source are a critical security risk.",
		Stage:       StageSecurity,
		Severity:    SeverityCritical,
		Run: func(rootDir string) Result {
			c := r.mustFind("SEC-004")
			// Detect secrets only when they appear as quoted value assignments
			// (key="<value>" or key: '<value>') or as PEM private key headers.
			// This avoids false positives on code that merely references key names.
			var found []string
			_ = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}
				rel, _ := filepath.Rel(rootDir, path)
				if strings.HasPrefix(rel, ".git/") {
					return nil
				}
				ext := strings.ToLower(filepath.Ext(path))
				for _, skip := range []string{".jpg", ".jpeg", ".png", ".gif", ".ico", ".pdf", ".zip", ".tar", ".gz", ".exe", ".bin"} {
					if ext == skip {
						return nil
					}
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return nil
				}
				lower := strings.ToLower(string(data))
				// PEM private key headers: only trigger when the header appears
				// on its own line (real PEM format), not inside a quoted string.
				for _, pem := range []string{
					"-----begin rsa private key-----",
					"-----begin openssh private key-----",
					"-----begin ec private key-----",
					"-----begin private key-----",
				} {
					idx := strings.Index(lower, pem)
					for idx >= 0 {
						// The character immediately after the header must be \n (real PEM)
						after := idx + len(pem)
						if after < len(lower) && lower[after] == '\n' {
							found = append(found, fmt.Sprintf("%s (PEM private key)", rel))
							return nil
						}
						next := strings.Index(lower[idx+1:], pem)
						if next < 0 {
							break
						}
						idx = idx + 1 + next
					}
				}
				// For key=value / key: value patterns, require the value to be
				// quoted and >=8 chars to reduce false positives on variable names.
				keyPatterns := []string{
					"password", "passwd", "secret", "api_key", "apikey",
					"access_token", "auth_token", "private_key", "aws_secret_access_key",
				}
				for _, kp := range keyPatterns {
					idx := strings.Index(lower, kp)
					for idx >= 0 {
						rest := lower[idx+len(kp):]
						trimmed := strings.TrimLeft(rest, " \t")
						if len(trimmed) > 0 && (trimmed[0] == '=' || trimmed[0] == ':') {
							valPart := strings.TrimLeft(trimmed[1:], " \t")
							if len(valPart) > 1 && (valPart[0] == '"' || valPart[0] == '\''  ) {
								quote := valPart[0]
								end := strings.IndexByte(valPart[1:], quote)
								if end >= 8 && valPart[1] != '$' && valPart[1] != '%' && valPart[1] != '{' {
									found = append(found, fmt.Sprintf("%s (key: %q)", rel, kp))
									return nil
								}
							}
						}
						next := strings.Index(lower[idx+1:], kp)
						if next < 0 {
							break
						}
						idx = idx + 1 + next
					}
				}
				return nil
			})
			if len(found) > 0 {
				return failResult(c, fmt.Sprintf("Potential secrets found in %d file(s): %s", len(found), strings.Join(found, ", ")),
					"Remove secrets from source code. Use environment variables or a secrets manager.")
			}
			return passResult(c, "No obvious secret patterns detected")
		},
	})
	r.register(&Check{
		ID:          "SEC-005",
		Name:        "Pre-commit hooks configured",
		Description: "Pre-commit hooks catch issues before code reaches the repository.",
		Stage:       StageSecurity,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("SEC-005")
			for _, p := range []string{".pre-commit-config.yaml", ".pre-commit-config.yml"} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return warnResult(c, "No pre-commit configuration found",
				"Add .pre-commit-config.yaml. See https://pre-commit.com/")
		},
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 4 – Testing
// ─────────────────────────────────────────────────────────────────────────────

func (r *Registry) registerTestingChecks() {
	r.register(&Check{
		ID:          "TST-001",
		Name:        "Test files exist",
		Description: "Test files demonstrate that the project has automated tests.",
		Stage:       StageTesting,
		Severity:    SeverityCritical,
		Run: func(rootDir string) Result {
			c := r.mustFind("TST-001")
			testPatterns := []struct {
				glob string
				lang string
			}{
				{"**/*_test.go", "Go"},
				{"**/*.test.js", "JavaScript"},
				{"**/*.spec.js", "JavaScript"},
				{"**/*.test.ts", "TypeScript"},
				{"**/*.spec.ts", "TypeScript"},
				{"**/test_*.py", "Python"},
				{"**/*_test.py", "Python"},
				{"**/spec/**/*.rb", "Ruby"},
			}

			for _, tp := range testPatterns {
				found := false
				_ = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
					if err != nil || found || d.IsDir() {
						return nil
					}
					rel, _ := filepath.Rel(rootDir, path)
					if strings.HasPrefix(rel, ".git/") {
						return nil
					}
					matched, _ := filepath.Match(filepath.Base(tp.glob), d.Name())
					if !matched {
						// try suffix
						if strings.HasSuffix(d.Name(), "_test.go") ||
							strings.HasSuffix(d.Name(), ".test.js") ||
							strings.HasSuffix(d.Name(), ".spec.js") ||
							strings.HasSuffix(d.Name(), ".test.ts") ||
							strings.HasSuffix(d.Name(), ".spec.ts") ||
							strings.HasPrefix(d.Name(), "test_") ||
							strings.HasSuffix(d.Name(), "_test.py") {
							matched = true
						}
					}
					if matched {
						found = true
					}
					return nil
				})
				if found {
					return passResult(c, fmt.Sprintf("%s test files found", tp.lang))
				}
			}
			return failResult(c, "No test files found",
				"Add tests alongside your implementation code.")
		},
	})

	r.register(&Check{
		ID:          "TST-002",
		Name:        "Test coverage configuration",
		Description: "Coverage configuration ensures test coverage is tracked.",
		Stage:       StageTesting,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("TST-002")
			// Check for coverage flags in CI workflows
			for _, term := range []string{"-cover", "--coverage", "codecov", "coveralls", "cover.out"} {
				if walkContains(rootDir, ".github/workflows", term) {
					return passResult(c, fmt.Sprintf("Coverage term (%q) found in workflows", term))
				}
			}
			// Check for coverage config files
			for _, p := range []string{".codecov.yml", "codecov.yaml", ".coveralls.yml"} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return warnResult(c, "No test coverage configuration found",
				"Add coverage reporting (e.g. go test -cover, codecov.io).")
		},
	})

	r.register(&Check{
		ID:          "TST-003",
		Name:        "Issue templates exist",
		Description: "Issue templates standardise bug reports and feature requests.",
		Stage:       StageTesting,
		Severity:    SeverityLow,
		Run: func(rootDir string) Result {
			c := r.mustFind("TST-003")
			if dirExists(rootDir, ".github/ISSUE_TEMPLATE") {
				return passResult(c, ".github/ISSUE_TEMPLATE/ directory found")
			}
			for _, p := range []string{".github/issue_template.md", ".github/ISSUE_TEMPLATE.md"} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return warnResult(c, "No issue templates found",
				"Add issue templates in .github/ISSUE_TEMPLATE/.")
		},
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 5 – Dependencies
// ─────────────────────────────────────────────────────────────────────────────

func (r *Registry) registerDependencyChecks() {
	r.register(&Check{
		ID:          "DEP-001",
		Name:        "Dependency lock file exists",
		Description: "Lock files ensure reproducible builds and prevent silent upgrades.",
		Stage:       StageDependencies,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("DEP-001")
			for _, p := range []string{
				"go.sum",
				"package-lock.json",
				"yarn.lock",
				"pnpm-lock.yaml",
				"Pipfile.lock",
				"poetry.lock",
				"Gemfile.lock",
				"Cargo.lock",
			} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return failResult(c, "No dependency lock file found",
				"Commit your lock file (go.sum, package-lock.json, etc.) to ensure reproducible builds.")
		},
	})

	r.register(&Check{
		ID:          "DEP-002",
		Name:        "Dependency manifest exists",
		Description: "A manifest file explicitly declares project dependencies and versions.",
		Stage:       StageDependencies,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("DEP-002")
			for _, p := range []string{
				"go.mod",
				"package.json",
				"requirements.txt",
				"Pipfile",
				"pyproject.toml",
				"Gemfile",
				"Cargo.toml",
				"pom.xml",
				"build.gradle",
			} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("%s found", p))
				}
			}
			return failResult(c, "No dependency manifest found",
				"Add a dependency manifest (e.g. go.mod, package.json).")
		},
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 6 – Observability
// ─────────────────────────────────────────────────────────────────────────────

func (r *Registry) registerObservabilityChecks() {
	r.register(&Check{
		ID:          "OBS-001",
		Name:        "Structured logging present",
		Description: "Structured logging enables machine-readable log analysis.",
		Stage:       StageObservability,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("OBS-001")
			// Common structured logging libraries
			logLibs := map[string][]string{
				"go.mod": {"log/slog", "go.uber.org/zap", "github.com/sirupsen/logrus", "github.com/rs/zerolog"},
				"package.json": {"winston", "pino", "bunyan"},
				"requirements.txt": {"structlog", "loguru"},
			}
			for manifest, libs := range logLibs {
				if fileExists(rootDir, manifest) {
					for _, lib := range libs {
						if fileContains(rootDir, manifest, lib) {
							return passResult(c, fmt.Sprintf("Structured logging library %q found in %s", lib, manifest))
						}
					}
				}
			}
			// Fallback: check for log.* calls in source
			for _, term := range []string{"log.Info", "log.Error", "log.Debug", "logger."} {
				if walkContains(rootDir, ".", term) {
					return passResult(c, fmt.Sprintf("Logging calls (%q) detected in source", term))
				}
			}
			return warnResult(c, "No structured logging library detected",
				"Add a structured logging library (e.g. log/slog for Go, pino for Node.js).")
		},
	})

	r.register(&Check{
		ID:          "OBS-002",
		Name:        "Error handling present",
		Description: "Explicit error handling prevents silent failures in agentic pipelines.",
		Stage:       StageObservability,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("OBS-002")
			// Look for error handling patterns
			for _, term := range []string{"if err != nil", "catch (", "except ", "rescue ", ".unwrap()"} {
				if walkContains(rootDir, ".", term) {
					return passResult(c, fmt.Sprintf("Error handling pattern (%q) found in source", term))
				}
			}
			return warnResult(c, "No error handling patterns detected",
				"Implement explicit error handling throughout the codebase.")
		},
	})

	r.register(&Check{
		ID:          "OBS-003",
		Name:        "Metrics or tracing configured",
		Description: "Metrics and distributed tracing enable runtime observability.",
		Stage:       StageObservability,
		Severity:    SeverityLow,
		Run: func(rootDir string) Result {
			c := r.mustFind("OBS-003")
			terms := []string{
				"prometheus", "opentelemetry", "otelhttp", "datadog", "newrelic",
				"jaeger", "zipkin", "sentry", "metrics", "tracer",
			}
			for _, term := range terms {
				if walkContains(rootDir, ".", term) {
					return passResult(c, fmt.Sprintf("Observability term (%q) found in source", term))
				}
			}
			return warnResult(c, "No metrics/tracing library detected",
				"Add observability instrumentation (e.g. OpenTelemetry).")
		},
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 7 – Documentation
// ─────────────────────────────────────────────────────────────────────────────

func (r *Registry) registerDocumentationChecks() {
	r.register(&Check{
		ID:          "DOC-001",
		Name:        "README contains installation instructions",
		Description: "Installation instructions in the README reduce friction for new users.",
		Stage:       StageDocumentation,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("DOC-001")
			for _, p := range []string{"README.md", "README.rst", "README.txt"} {
				if fileExists(rootDir, p) {
					for _, keyword := range []string{"install", "Install", "brew", "apt", "pip install", "go install", "npm install"} {
						if fileContains(rootDir, p, keyword) {
							return passResult(c, fmt.Sprintf("Installation instructions found in %s", p))
						}
					}
					return warnResult(c, fmt.Sprintf("%s exists but lacks installation instructions", p),
						"Add an Installation section to your README.")
				}
			}
			return Result{
				CheckID: c.ID, Name: c.Name, Stage: c.Stage, Severity: c.Severity,
				Status: StatusSkip, Message: "No README found (covered by FND-001)",
			}
		},
	})

	r.register(&Check{
		ID:          "DOC-002",
		Name:        "README contains usage examples",
		Description: "Usage examples help users understand how to operate the project.",
		Stage:       StageDocumentation,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("DOC-002")
			for _, p := range []string{"README.md", "README.rst", "README.txt"} {
				if fileExists(rootDir, p) {
					for _, keyword := range []string{"Usage", "usage", "Example", "example", "Getting Started", "Quick Start"} {
						if fileContains(rootDir, p, keyword) {
							return passResult(c, fmt.Sprintf("Usage section found in %s", p))
						}
					}
					return warnResult(c, fmt.Sprintf("%s exists but lacks usage examples", p),
						"Add a Usage or Examples section to your README.")
				}
			}
			return Result{
				CheckID: c.ID, Name: c.Name, Stage: c.Stage, Severity: c.Severity,
				Status: StatusSkip, Message: "No README found (covered by FND-001)",
			}
		},
	})

	r.register(&Check{
		ID:          "DOC-003",
		Name:        "API or spec documentation exists",
		Description: "API documentation (OpenAPI, godoc, etc.) enables consumers to integrate confidently.",
		Stage:       StageDocumentation,
		Severity:    SeverityLow,
		Run: func(rootDir string) Result {
			c := r.mustFind("DOC-003")
			// OpenAPI spec
			for _, p := range []string{"openapi.yaml", "openapi.json", "swagger.yaml", "swagger.json", "api/openapi.yaml"} {
				if fileExists(rootDir, p) {
					return passResult(c, fmt.Sprintf("API spec found: %s", p))
				}
			}
			// godoc or docs directory
			if dirExists(rootDir, "docs") || dirExists(rootDir, "doc") {
				return passResult(c, "docs/ directory found")
			}
			return warnResult(c, "No API or spec documentation found",
				"Add API documentation (e.g. OpenAPI spec or a docs/ directory).")
		},
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 8 – Agentic Guardrails
// ─────────────────────────────────────────────────────────────────────────────

func (r *Registry) registerAgenticChecks() {
	r.register(&Check{
		ID:          "AGT-001",
		Name:        "Input validation patterns present",
		Description: "Agentic pipelines must validate inputs to prevent prompt injection and bad data.",
		Stage:       StageAgentic,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("AGT-001")
			patterns := []string{"validate", "sanitize", "sanitise", "schema", "json.Unmarshal", "json.NewDecoder", "validator"}
			for _, p := range patterns {
				if walkContains(rootDir, ".", p) {
					return passResult(c, fmt.Sprintf("Input validation pattern (%q) found", p))
				}
			}
			return warnResult(c, "No explicit input validation patterns detected",
				"Add input validation (schema validation, sanitisation) at agent entry points.")
		},
	})

	r.register(&Check{
		ID:          "AGT-002",
		Name:        "Rate limiting or backoff patterns present",
		Description: "Rate limiting and retry-with-backoff protect agentic pipelines from thundering-herd failures.",
		Stage:       StageAgentic,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("AGT-002")
			patterns := []string{"rate limit", "ratelimit", "rate_limit", "backoff", "retry", "Retry", "time.Sleep", "exponential"}
			for _, p := range patterns {
				if walkContains(rootDir, ".", p) {
					return passResult(c, fmt.Sprintf("Rate-limiting/backoff pattern (%q) found", p))
				}
			}
			return warnResult(c, "No rate limiting or backoff patterns detected",
				"Implement rate limiting and exponential backoff for external API calls.")
		},
	})

	r.register(&Check{
		ID:          "AGT-003",
		Name:        "Timeout handling present",
		Description: "Timeouts prevent hung goroutines and stalled agentic pipelines.",
		Stage:       StageAgentic,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("AGT-003")
			patterns := []string{"context.WithTimeout", "context.WithDeadline", "SetTimeout", "timeout", "Timeout", "ctx.Done"}
			for _, p := range patterns {
				if walkContains(rootDir, ".", p) {
					return passResult(c, fmt.Sprintf("Timeout pattern (%q) found", p))
				}
			}
			return warnResult(c, "No timeout handling detected",
				"Use context.WithTimeout or equivalent to bound all external calls.")
		},
	})

	r.register(&Check{
		ID:          "AGT-004",
		Name:        "Output/response validation present",
		Description: "Validating agent output prevents propagation of malformed or harmful responses.",
		Stage:       StageAgentic,
		Severity:    SeverityHigh,
		Run: func(rootDir string) Result {
			c := r.mustFind("AGT-004")
			patterns := []string{"output", "response", "result", "assert", "verify", "check"}
			matchCount := 0
			for _, p := range patterns {
				if walkContains(rootDir, ".", p) {
					matchCount++
				}
			}
			if matchCount >= 2 {
				return passResult(c, "Output/response handling patterns found in source")
			}
			return warnResult(c, "Limited output validation patterns detected",
				"Add explicit output validation before passing results downstream.")
		},
	})

	r.register(&Check{
		ID:          "AGT-005",
		Name:        "Context / state management present",
		Description: "Explicit context passing enables traceability and cancellation across pipeline stages.",
		Stage:       StageAgentic,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("AGT-005")
			patterns := []string{"context.Context", "ctx context", "WithContext", "context.Background", "state", "State"}
			for _, p := range patterns {
				if walkContains(rootDir, ".", p) {
					return passResult(c, fmt.Sprintf("Context/state pattern (%q) found", p))
				}
			}
			return warnResult(c, "No explicit context or state management detected",
				"Pass context.Context through all pipeline stages for cancellation and tracing.")
		},
	})

	r.register(&Check{
		ID:          "AGT-006",
		Name:        "Audit logging or traceability present",
		Description: "Audit trails allow post-hoc review of agentic decisions.",
		Stage:       StageAgentic,
		Severity:    SeverityMedium,
		Run: func(rootDir string) Result {
			c := r.mustFind("AGT-006")
			patterns := []string{"audit", "trace", "traceid", "trace_id", "request_id", "requestID", "correlation"}
			for _, p := range patterns {
				if walkContains(rootDir, ".", p) {
					return passResult(c, fmt.Sprintf("Audit/traceability pattern (%q) found", p))
				}
			}
			return warnResult(c, "No audit logging or traceability patterns detected",
				"Add trace IDs and audit logging to all agentic pipeline stages.")
		},
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Internal helpers
// ─────────────────────────────────────────────────────────────────────────────

// mustFind returns the check with the given ID. Panics if not found (programming error).
func (r *Registry) mustFind(id string) *Check {
	for _, c := range r.checks {
		if c.ID == id {
			return c
		}
	}
	panic(fmt.Sprintf("overguard: check %q not registered", id))
}
