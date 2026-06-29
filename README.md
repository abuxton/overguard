# overguard

[![CI](https://img.shields.io/github/actions/workflow/status/abuxton/overguard/ci.yml?label=CI)](https://github.com/abuxton/overguard/actions/workflows/ci.yml)
[![overguard](https://img.shields.io/github/actions/workflow/status/abuxton/overguard/overguard.yml?label=guardrails)](https://github.com/abuxton/overguard/actions/workflows/overguard.yml)
[![pre-commit](https://img.shields.io/github/actions/workflow/status/abuxton/overguard/pre-commit.yml?label=pre-commit)](https://github.com/abuxton/overguard/actions/workflows/pre-commit.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/abuxton/overguard)](https://goreportcard.com/report/github.com/abuxton/overguard)
[![License](https://img.shields.io/github/license/abuxton/overguard)](LICENSE)

**overguard** is a Go CLI tool that scans any GitHub project and scores its
adherence to agentic-pipeline guardrails across eight stages.

> Inspired by the principle that well-guarded pipelines are observable,
> testable, and auditable at every stage.

---

## Agentic Pipeline Stages

| # | Stage | What is checked |
|---|-------|-----------------|
| 1 | **Foundation** | README, LICENSE, .gitignore, SECURITY, CONTRIBUTING, CHANGELOG |
| 2 | **CI/CD Pipeline** | Workflows, test/lint steps, pinned action refs, release automation, PR template |
| 3 | **Security** | Dependabot/Renovate, code scanning, CODEOWNERS, secrets in code, pre-commit |
| 4 | **Testing** | Test files, coverage config, issue templates |
| 5 | **Dependencies** | Lock files, dependency manifests |
| 6 | **Observability** | Structured logging, error handling, metrics/tracing |
| 7 | **Documentation** | Install instructions, usage examples, API docs |
| 8 | **Agentic Guardrails** | Input validation, rate limiting/backoff, timeouts, output validation, context/state, audit logging |

Each check is scored by severity (critical → low) and aggregated into a
weighted percentage per stage and overall.

---

## Installation

### Homebrew (macOS / Linux)

```bash
brew tap abuxton/overguard
brew install overguard
```

### From source

```bash
go install github.com/abuxton/overguard/cmd/overguard@latest
```

### Download a release binary

Grab the latest binary from the
[Releases page](https://github.com/abuxton/overguard/releases).

---

## Quick Start

```bash
# 1. Initialise a config file in your project
cd /path/to/your/project
overguard init

# 2. Scan the project
overguard scan

# 3. Scan with verbose output and markdown report
overguard scan --verbose --format markdown

# 4. Fail CI when thresholds are not met
overguard scan --fail-on-threshold
```

---

## Usage

```
overguard [command] [flags]

Commands:
  init     Create a default .overguard.yaml configuration file
  scan     Scan a project directory for guardrail compliance
  version  Print overguard version

Global flags:
  -c, --config string    Path to .overguard.yaml (default: ./.overguard.yaml)
  -f, --format string    Output format: text, json, markdown (default: text)
  -v, --verbose          Show all check results and remediation advice

Scan flags:
  -d, --dir string          Directory to scan (default: current directory)
      --fail-on-threshold   Exit 1 when thresholds are not met
```

---

## Configuration

`overguard init` creates a `.overguard.yaml` in your project root:

```yaml
version: "1"

ignore:
  paths:
    - vendor/
    - node_modules/
    - .git/
  patterns:
    - "*.pb.go"
    - "*.generated.go"

stages:
  foundation: true
  cicd: true
  security: true
  testing: true
  dependencies: true
  observability: true
  documentation: true
  agentic: true

output:
  format: text      # text | json | markdown
  verbose: false

thresholds:
  overall: 60       # minimum overall % score to pass
  per_stage: 40     # minimum % per stage to pass
```

### Ignoring paths and patterns

Add globs to `ignore.paths` (directory prefixes) or `ignore.patterns`
(filename globs) to skip specific files or directories.

---

## Git Workflow Integration

### GitHub Actions

Add the `overguard` workflow to your repository's `.github/workflows/`:

```yaml
# .github/workflows/overguard.yml
name: overguard

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main, develop]

jobs:
  overguard:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go build -o overguard ./cmd/overguard
      - run: ./overguard scan --fail-on-threshold
```

This repository ships this workflow in [`.github/workflows/overguard.yml`](.github/workflows/overguard.yml).

### Pre-commit hook

```yaml
# .pre-commit-config.yaml
- repo: local
  hooks:
    - id: overguard
      name: overguard guardrail scan
      language: golang
      entry: overguard scan --fail-on-threshold
      pass_filenames: false
```

---

## Exit Codes

| Code | Meaning |
|------|---------|
| `0`  | All thresholds met |
| `1`  | Thresholds not met (`--fail-on-threshold` set) |
| `2`  | Fatal error |

---

## Development

```bash
# Clone
git clone https://github.com/abuxton/overguard.git
cd overguard

# Test
go test ./...

# Build
go build -o overguard ./cmd/overguard

# Scan the project itself
./overguard scan --verbose
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full contribution guide.

---

## License

[MIT](LICENSE)

> NOTE: `skills-lock.json` is present – run `npx skills experimental_install` to install skills.
