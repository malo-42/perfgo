# Contributing to perfgo

Bug reports, ideas and pull requests are welcome.

## Report a bug

Include:

- `perfgo version` and `go version`;
- the command and its complete output, or the dashboard run;
- a small repository or commit range that reproduces the problem.

Benchmarks are noisy. For a suspicious verdict, retry with `-count 20` and report whether it changes.

## Make a change

1. Open an issue first for a significant design change.
2. Create a focused branch and use English [Conventional Commits](https://www.conventionalcommits.org/): `fix(stats): handle tied samples`.
3. Add a regression test before fixing a bug. Use table-driven tests, `httptest` for HTTP and real PostgreSQL for store/queue tests.
4. Keep generated files current with `make sqlc` and `make web`.
5. Update the relevant guide and `CHANGELOG.md`.
6. Run `make test-all` when Docker is available, or the checks listed in [development](docs/development.md#checks).

Code, comments, documentation and commits are in English. Keep changes small, wrap errors with `%w`, use `log/slog`, and preserve the dependency rules enforced by `.golangci.yml`.

See [development](docs/development.md) for setup and commands, [architecture](docs/ARCHITECTURE.md) for package boundaries, and [releases](docs/release.md) for the release process.
