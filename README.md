# scaffold-golang

Production-ready Go project scaffold. Covers testing, mocking, lint, CI, release, and coding standards — with zero assumptions about the application type.

Use this as the starting point for any Go project: library, REST API, gRPC service, CLI, background worker, etc. The delivery layer is intentionally absent — add only what your project needs.

---

## What is included

| Category | What | Why it's generic |
|---|---|---|
| **Testing** | `testify`, `go.uber.org/mock` | Works for any Go code |
| **Lint** | `golangci.yml` (16 linters, cyclomatic/cognitive ≤ 15) | Language-level rules, not app-type rules |
| **CI** | GitHub Actions: tests + SonarCloud + Snyk | Any Go project benefits from these |
| **Release** | `release.yml` (test gate on tags) + optional `.goreleaser.yml` | Release strategy is left for you to choose |
| **Versioning** | `release-please-config.json` (conventional commits) | Works for any project |
| **Dependency updates** | `dependabot.yml` (Go modules + Actions, weekly) | Universal |
| **Standards** | `CLAUDE.md` (code style + test rules + ADR workflow) | Language-level, not framework-level |
| **Architecture skeleton** | `internal/features/example/` (domain + port + service + test) | Hexagonal pattern works for any delivery layer |

## What is NOT included (intentionally)

- `cmd/` entry point — add if building a binary
- HTTP router, gRPC server, CLI framework — add what your project needs
- Docker, Kubernetes manifests — add if deploying a service
- Database migrations — add if your project has persistence

---

## Placeholder Reference

> **For AI assistants:** when initializing this scaffold for a new project, replace every placeholder below in the files listed. Run `scripts/rename-project` or apply substitutions manually. Always run `go mod tidy` afterwards.

| Placeholder | Files | What it represents |
|---|---|---|
| `github.com/YOUR_ORG/myapp` | `go.mod`, all `*.go` import paths | Full Go module path |
| `YOUR_ORG` | `go.mod`, `sonar-project.properties`, `.github/workflows/release.yml`, `LICENSE`, `.goreleaser.yml` | GitHub organization or username |
| `myapp` | `sonar-project.properties`, `.goreleaser.yml` | Short project/binary name |
| `YOUR_ORG_myapp` | `sonar-project.properties` (`sonar.projectKey`) | SonarQube project key — convention: `ORG_PROJECTNAME` |
| `SHORT_DESCRIPTION` | `.goreleaser.yml` | One-line description (only if using goreleaser for a binary) |

### Rename scope per file

```
go.mod
  module github.com/YOUR_ORG/myapp    → module github.com/<org>/<project>

internal/**/*.go  (and any other *.go)
  "github.com/YOUR_ORG/myapp/..."    → "github.com/<org>/<project>/..."

sonar-project.properties
  sonar.projectKey=YOUR_ORG_myapp    → <org>_<project>
  sonar.organization=YOUR_ORG        → <org>

.github/workflows/release.yml
  HOMEBREW_TAP_OWNER: YOUR_ORG       → <org>   (only if using goreleaser)

.goreleaser.yml  (only if building a binary — otherwise delete this file)
  myapp  occurrences                 → <project>
  YOUR_ORG occurrences               → <org>
  SHORT_DESCRIPTION                  → one-line description

LICENSE
  Copyright (c) 2025 YOUR_ORG        → Copyright (c) <year> <org>
```

---

## Getting Started

### Option 1 — Ask Claude (recommended)

Open Claude Code in the directory of the new project and say:

```
Initialize this scaffold for project "myservice" with:
  - Module path: github.com/acme/myservice
  - GitHub org: acme
```

Claude will read this README, apply all substitutions, and run `go mod tidy`.

### Option 2 — Run the rename script

```bash
sh scripts/rename-project <project-name> <module-path> <github-org>

# Example:
sh scripts/rename-project myservice github.com/acme/myservice acme
```

### Option 3 — Manual

1. Apply all substitutions from the table above
2. Run `go mod tidy`
3. `sh scripts/setup` — installs golangci-lint + git pre-push hook
4. `make check` — verifies everything compiles and tests pass

---

## Architecture Skeleton

The scaffold ships a single placeholder feature that demonstrates the **Hexagonal Architecture** pattern. Rename or delete it when adding real features.

```
internal/
└── features/
    └── example/          ← rename or delete
        ├── domain.go     Domain types — no external dependencies
        ├── port.go       Interfaces (the "ports")
        ├── service.go    Business rules — depends only on ports
        └── service_test.go
```

### Delivery layer (add as needed)

The delivery layer is not included. Add only what your project requires:

```
# REST API
internal/transport/http/

# gRPC service
internal/transport/grpc/

# CLI binary
cmd/<name>/
internal/app/cli/

# Background worker / queue consumer
internal/worker/
```

Features never import the delivery layer. Wiring lives in `main.go` or the equivalent entry point.

---

## Make Targets

```
make fmt          Run gofmt on all .go files
make lint         Run golangci-lint
make test         Run all tests
make coverage     Run tests and generate coverage.out (used by SonarCloud)
make complexity   Fail if any function exceeds cyclomatic complexity 15
make check        fmt + lint + test  (also the pre-push gate)
make hooks        Install golangci-lint + git pre-push hook
```

---

## CI/CD

### On every push / pull request (`ci.yml`)

1. **Cyclomatic complexity check** — fails if any function exceeds 15
2. **Unit tests with coverage** — generates `coverage.out`
3. **SonarCloud scan** — code quality + coverage metrics
4. **Snyk security scan** — dependency vulnerability scan; results in GitHub Security tab

### On `v*` tag push (`release.yml`)

A test gate runs. Add your release strategy as a job after it:

- **Binary / CLI** → uncomment the goreleaser job and configure `.goreleaser.yml`
- **REST API / service** → add a Docker build + push job
- **Library** → the test gate is sufficient; no extra job needed

### Dependency updates

Dependabot opens weekly PRs for Go modules and GitHub Actions.

---

## Required GitHub Secrets

Configure in **Settings → Secrets and variables → Actions**.

| Secret | Required for | Notes |
|---|---|---|
| `SONAR_TOKEN` | SonarCloud scan in CI | Get from sonarcloud.io |
| `SNYK_TOKEN` | Snyk security scan in CI | Get from snyk.io |
| `TAP_GITHUB_TOKEN` | Homebrew publish in release | Only if using `.goreleaser.yml` with `brews` |

`GITHUB_TOKEN` is provided automatically — no setup needed.

To disable SonarCloud or Snyk, remove the relevant step from `.github/workflows/ci.yml`.

---

## Coding Standards

See `CLAUDE.md` for the full standards enforced in this project:

- Function size and complexity limits
- Test naming, structure, and coverage gate (89%)
- Mocking with `go.uber.org/mock`
- Port conventions for hexagonal architecture
- ADR workflow (`docs/adr/`)
