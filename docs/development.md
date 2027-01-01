# Development

## Setup

Install Go (see `go.mod`), Git, Make, gcc, golangci-lint v2.16, sqlc v1.31.1 and Node.js 22.12+ with npm. Docker with Compose is needed for PostgreSQL, sandbox and full-stack tests.

On Fedora or WSL 2:

```sh
make install       # idempotent; installs only missing tools
make test-all      # PostgreSQL + all checks
```

`DRY_RUN=1 make install` prints the plan. `INSTALL_DOCKER=0` and `INSTALL_NODE=0` skip those tools. Under WSL, `node` and `npm` must be Linux binaries, not Windows interop commands.

Node.js is only needed for the dashboard. Its generated build is committed, so `go build` and `go install` need Go alone.

## Checks

| Target | Purpose |
| --- | --- |
| `make build` | Build all binaries into `bin/` |
| `make fmt` | Run gofmt and goimports through golangci-lint |
| `make vet` | Run `go vet ./...` |
| `make lint` | Run golangci-lint, including dependency rules |
| `make test` | Run `go test -race ./...` |
| `make check` | Vet, lint and race tests |
| `make db` | Start PostgreSQL on `localhost:5432` |
| `make test-db` | Race-test packages that use PostgreSQL |
| `make test-all` | Start PostgreSQL, then run all Go/Web checks |
| `make web` | Regenerate the OpenAPI client and `web/dist` |
| `make web-check` | Regenerate, typecheck, test and detect uncommitted output |
| `make web-dev` | Vite development server on `:5173` |
| `make up`, `make down` | Start or stop the Compose stack |
| `make images` | Build API and worker images |
| `make dist` | Build release archives and notes |

Without `PERFGO_TEST_DATABASE_URL` (or its legacy fallback `BENCHWATCH_TEST_DATABASE_URL`), PostgreSQL tests skip. The new variable wins when both are set. Docker tests skip when no daemon is reachable; `-short` skips tests that invoke Go, Git or Docker. Docker tests prune containers carrying the stable sandbox label, including legacy ones, so do not run them beside a production worker on the same daemon.

To run the real-project benchmark test:

```sh
git clone https://github.com/google/uuid /tmp/uuid
PERFGO_REAL_MODULE=/tmp/uuid go test -run '^TestRealProject$' -v ./internal/bench/
```

CI additionally runs `govulncheck` and starts the Compose stack. See [.github/workflows/ci.yml](../.github/workflows/ci.yml).

## Generated files

| Source | Generated output | Command |
| --- | --- | --- |
| `internal/store/queries/*.sql`, `migrations/` | `internal/store/*.sql.go` | `make sqlc` |
| `internal/httpapi/openapi.json` | `web/src/schema.d.ts` | `make web` |
| `web/src/`, `web/index.html` | `web/dist/` | `make web` |

`openapi.json` is a manually maintained source embedded by the API, not a generated file. Edit it with the routes, then run `make web`. Do not edit sqlc output or `schema.d.ts` alone. Commit generated changes; `make web-check` verifies they are current.

## Conventions

- Add a failing regression test before a bug fix, then the smallest correction.
- Keep `internal/stats` standard-library-only and core packages independent of infrastructure.
- Keep `cmd/perfgo` independent of server, database and Docker packages.
- Use `httptest` for HTTP and real PostgreSQL for store/queue behavior.
- Wrap errors with `%w`; do not discard them. Use `log/slog` for logs.
- Preserve applied migrations and persistent identifiers. Add a new migration instead of rewriting history.
- Keep code, comments and documentation concise and in English.

Package boundaries and data flow are in [architecture](ARCHITECTURE.md). User-facing changes also require a documentation and changelog update.
