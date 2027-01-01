# perfgo

[![CI](https://github.com/malo-42/perfgo/actions/workflows/ci.yml/badge.svg)](https://github.com/malo-42/perfgo/actions/workflows/ci.yml)

Continuous benchmarking for Go. perfgo compares two versions, detects significant regressions and points to likely causes using compiler decisions and CPU/allocation profiles.

It is available as a standalone CLI, a GitHub Action, and a self-hosted GitHub App with PostgreSQL, workers and a dashboard.

## CLI quick start

Install with Go (see `go.mod` for the required version) and Git:

```sh
go install github.com/malo-42/perfgo/v2/cmd/perfgo@latest
perfgo version
```

From a Go module in a Git repository:

```sh
perfgo compare                 # HEAD vs working tree
perfgo compare main            # main vs working tree
perfgo compare main...feature  # merge base vs feature
perfgo compare pr:123          # pull request base vs head
```

Each version is measured in a temporary directory; the working tree is not modified. Base and head run alternately to reduce drift. The report shows medians, 95% confidence intervals, deltas and Mann–Whitney p-values. A regression must be significant and exceed the configurable threshold (5% by default).

Exit codes are `0` without regression, `1` with a regression, `2` on error and `130` when interrupted. See [the CLI guide](docs/cli.md) for all commands and options.

## GitHub Action

```yaml
name: perfgo
on: pull_request
permissions:
  contents: read
  pull-requests: write
jobs:
  benchmark:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with: {fetch-depth: 0}
      - uses: actions/setup-go@v7
        with: {go-version-file: go.mod}
      - uses: malo-42/perfgo@v2
```

The action updates one pull-request comment and writes the report to the job summary. Pin a major tag, an exact tag or a full commit SHA. See [GitHub integration](docs/github.md).

## Self-hosted service

On Linux with Docker and Compose:

```sh
git clone https://github.com/malo-42/perfgo
cd perfgo
cp .env.example .env           # set the database password and URL
make up
```

Open <http://localhost:8080>. The optional `https` and `monitoring` Compose profiles add Caddy and Prometheus. Without a GitHub App, the service still runs but sign-in and publication are disabled.

The dashboard shows benchmark history, live runs, verdicts and probable causes. Users sign in with GitHub and receive the permissions they have on each repository.

![A run in the dashboard](docs/images/dashboard-run.png)

## Documentation

- [CLI](docs/cli.md)
- [Architecture and statistics](docs/ARCHITECTURE.md)
- [GitHub Action and App](docs/github.md)
- [Deployment, configuration and operations](docs/operations.md)
- [Development](docs/development.md)
- [Releases](docs/release.md)
- [Design decisions](docs/adr/README.md)

## Upgrading from benchwatch

The command is now `perfgo`; configuration uses `PERFGO_*` and metrics use the `perfgo_` prefix. Existing `BENCHWATCH_*` variables, the `benchwatch:run` approval label and existing report comments remain accepted during the transition. Database and volume names are preserved. Sessions use a new cookie, so users sign in again. Update Action references, metric dashboards and alert rules. See [the upgrade notes](docs/operations.md#upgrading-from-benchwatch).

## Contributing

Bug reports and pull requests are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) and [the development guide](docs/development.md).

Licensed under [MIT](LICENSE).
