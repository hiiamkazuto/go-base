# AGENTS.md

Go development base following Clean Architecture and strict automated quality gates.

## Verification Workflow

Always run these commands after making changes:

```sh
mise run fix      # Auto-fix formatting, lint issues, and go.mod
mise run verify   # Full check: hk check --all + test (-race -shuffle=on) + govulncheck + build
```

Individual tasks:
- `mise run check` — Run all `hk` static checks (`golangci-lint`, `go mod tidy`, `actionlint`, `gitleaks`)
- `mise run test` — Run unit tests (`go test -race -shuffle=on -count=1 ./...`)
- `mise run vuln` — Run `govulncheck ./...`
- `mise run build` — Run `go build ./...`

## Architecture (Clean Architecture)

```text
cmd/server/           # Entrypoint (main.go: lifecycle, di.go: manual dependency wiring)
internal/
  domain/             # Entities, value objects, domain errors, repository interfaces
  usecase/            # Application use cases (depends ONLY on domain)
  adapter/http/       # Transport handlers & DTOs (depends on usecase & domain)
  infra/memory/       # Repository & external implementations (depends ONLY on domain)
```

Dependency rules are mechanically enforced by `depguard` in `.golangci.yml`:
- `domain` must NOT import `usecase`, `adapter`, `infra`, `net/http`, or `database/sql`.
- `usecase` must NOT import `adapter`, `infra`, `net/http`, or `database/sql`.
- `adapter` must NOT import `infra`.
- `infra` must NOT import `adapter` or `usecase`.

Never bypass `depguard` or linters with `//nolint` unless strictly justified (and always include a specific linter name and explanation).

## Tooling Policy

- **Go version (SSOT)**: pin the exact version in `go.mod` only (`mise.toml` and `Dockerfile` track the minor version with `GOTOOLCHAIN=auto`).
- **Linters and external binaries** (`hk`, `pkl`, `golangci-lint`, `govulncheck`, `actionlint`, `gitleaks`): manage in `mise.toml`. Do NOT add `golangci-lint` to `go.mod`.
- **Go code generators** (`mockgen`, `sqlc`, `stringer`, etc.): when needed, manage via Go's `tool` directive (`go get -tool <pkg>`) and invoke via `go tool <name>`.

## Coding & Testing Conventions

- Prefer Go standard library over third-party dependencies.
- Wrap errors with `fmt.Errorf("...: %w", err)` and inspect with `errors.Is` / `errors.As`.
- Write table-driven tests using the standard `testing` package (`t.Parallel()` where safe, `t.Helper()` in helpers).
- Maintain coverage thresholds checked by `mise run test-cover`: `internal/domain` >= 100%, `internal` >= 75%.
- Keep functions small and cohesive (`gocognit` limit is 20).
