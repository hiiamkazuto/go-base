# go-base

Go development base with Clean Architecture, `mise`, `hk`, `golangci-lint` v2, `go-test-coverage`, and GitHub Actions CI.

## Quick Start

```sh
mise trust
mise run setup
mise run verify
```

Run the sample HTTP server:

```sh
go run ./cmd/server
```

## Available Tasks

| Command | Description |
| --- | --- |
| `mise run setup` | Install tools via `mise` and register Git hooks via `hk` |
| `mise run fix` | Auto-fix formatting, lint issues, and `go.mod` |
| `mise run check` | Run all `hk` static checks (`golangci-lint`, `go mod tidy`, `actionlint`, `gitleaks`) |
| `mise run test` | Run unit tests with `-race -shuffle=on` |
| `mise run test-cover` | Run tests and enforce coverage thresholds (`.testcoverage.yml`) |
| `mise run vuln` | Run `govulncheck ./...` |
| `mise run build` | Build all packages |
| `mise run verify` | Run full verification (`check`, `test-cover`, `vuln`, `build`) |

## Starting a New Project from This Base

When reusing this repository for a new module, replace `github.com/hiiamkazuto/go-base` across **all** of the following so `depguard` and `goimports` remain active:

- `go.mod`
- `.golangci.yml` (`depguard` rules and `goimports.local-prefixes`)
- Go import paths (`cmd/`, `internal/`)
