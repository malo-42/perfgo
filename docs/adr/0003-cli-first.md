# ADR 0003: The CLI comes first

**Status:** accepted

## Context

perfgo could start as a hosted service (GitHub App, API, workers, dashboard). But a service is only useful once everything works end to end, and many developers will never install a GitHub App or host a server.

## Decision

The `perfgo` CLI is useful on its own: `go install`, zero configuration, and `perfgo compare` works on any Go repository with benchmarks. The core packages (`bench`, `stats`, `explain`, `workspace`) are written for the CLI, and the service reuses them unchanged. The `cli-standalone` dependency rule keeps `cmd/perfgo` free of server packages.

## Alternatives considered

- **Service first, CLI later**: rejected. Nothing usable for weeks, and the core logic would risk depending on the database or Docker.
- **Service only**: rejected. It excludes developers who just want to compare two commits locally.

## Consequences

- A useful tool early, testable on real open source projects at every step.
- The core stays pure and easy to test, since the CLI has no infrastructure.
- Some features (history, dashboard) only exist in the service, so the CLI and the service must keep the same verdicts and output wording.
