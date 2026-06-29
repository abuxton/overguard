# Contributing to overguard

Thank you for your interest in contributing! 🎉

## Development Setup

```bash
# Clone the repository
git clone https://github.com/abuxton/overguard.git
cd overguard

# Install dependencies
go mod download

# Run tests
go test ./...

# Build the binary
go build -o overguard ./cmd/overguard

# Run a scan on the project itself
./overguard scan --verbose
```

## Branching Strategy

This project follows [Gitflow](https://www.atlassian.com/git/tutorials/comparing-workflows/gitflow-workflow):

- `main` – production releases only
- `develop` – integration branch
- `feature/<short-description>` – new features branched from `develop`
- `fix/<short-description>` – bug fixes branched from `develop`
- `hotfix/<short-description>` – urgent fixes branched from `main`

## Commit Messages

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <short summary>
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`

## Adding a New Check

1. Choose the appropriate stage in `internal/checks/checks.go`.
2. Register your check in the corresponding `register*Checks()` method.
3. Give it a unique ID following the stage prefix convention (e.g. `FND-007`).
4. Add a test in `internal/checks/checks_test.go`.
5. Run `go test ./...` to verify.

## Pull Requests

- Keep PRs small and focused
- Ensure `go test ./...` passes
- Ensure `go vet ./...` passes
- Reference related issues with `Fixes #<issue>`
