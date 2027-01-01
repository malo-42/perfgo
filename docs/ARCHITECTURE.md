# Architecture

perfgo has a standalone CLI and an optional self-hosted service. Both share the same measurement and explanation code.

## Components

| Component | Responsibility |
| --- | --- |
| `cmd/perfgo` | Compare local Git versions without a server or Docker. |
| `cmd/api` | Verify webhooks, serve REST/SSE and the embedded dashboard, handle OAuth. |
| `cmd/worker` | Claim jobs, run measurements in Docker and publish results. |
| `internal/workspace` | Resolve and extract Git versions into temporary directories. |
| `internal/bench` | Compile once, alternate benchmark runs, parse samples and assign verdicts. |
| `internal/stats` | Medians, exact confidence intervals and exact Mann–Whitney U tests. |
| `internal/explain` | Diff compiler decisions, profiles and static call graphs. |
| `internal/store` | PostgreSQL access, embedded migrations, transactions and sqlc queries. |
| `internal/queue` | Transactional jobs, `SKIP LOCKED`, `LISTEN/NOTIFY`, retries and heartbeats. |
| `internal/sandbox` | Disposable, restricted containers for untrusted code. |
| `internal/github` | App authentication, webhooks, checks, comments and OAuth. |
| `internal/httpapi`, `web` | REST API, webhook handling, SSE and the TypeScript dashboard. |
| `internal/admin` | Private metrics, pprof and health endpoints. |

The API and worker never call each other; PostgreSQL is their only channel ([ADR 0001](adr/0001-postgresql-only-channel.md)).

## Dependency rules

`.golangci.yml` enforces three boundaries:

- `stats-pure`: `internal/stats` uses only the standard library.
- `core`: benchmark, statistics and explanation packages do not import infrastructure.
- `cli-standalone`: `cmd/perfgo` does not import the store, queue, HTTP API, sandbox or configuration.

## Comparison pipeline

1. Resolve `HEAD`, `.`, branches, tags, `A...B` or `pr:N`; extract each version.
2. Compile one test binary per version with `go test -c`.
3. Run base and head alternately (A, B, A, B…) to cancel drift.
4. Compare each benchmark and unit with a two-sided Mann–Whitney U test.
5. Report a regression or improvement only when p < `alpha` (0.05 by default) and the median changes by at least `threshold` (5% by default).
6. For regressions, rank up to three clues from changed escape/inlining decisions and increased CPU/allocation shares.

The report contains medians and exact 95% confidence intervals, not just averages. Verdicts are `regression`, `improvement`, `negligible`, unchanged (`~`), uncertain (`?`) and `modified`. Explanations are evidence-ranked clues, not proofs ([ADR 0002](adr/0002-mann-whitney.md)).

Modified benchmarks are marked unreliable. Changed functions outside the approximate static call graph are reported as uncovered; if no benchmark reaches the changes, no compilation is started.

## Service flow

```text
GitHub -> signed webhook -> API -> PostgreSQL jobs/results <- worker
   ^                                                   |-> Docker measurements
   |                                                   |-> checks and comments
Browser -> REST / SSE / dashboard <- API ----------------^
```

The API writes a run and its jobs in one transaction and answers without waiting for GitHub. Workers claim jobs, store samples and findings, then enqueue publication. Publication jobs reread current state, use a digest to avoid duplicate calls and hold a PostgreSQL advisory lock per run or pull request ([ADR 0004](adr/0004-github-publish-jobs.md)).

PostgreSQL `LISTEN/NOTIFY` feeds server-sent events. One listener per API process fans events out without blocking on slow browsers; reconnecting streams reread current state ([ADR 0005](adr/0005-sse-frameworkless-dashboard.md)).

## HTTP and data

`internal/httpapi` uses `http.ServeMux` with request IDs, structured logs, panic recovery, rate limits, cross-origin protection, timeouts and hashed session tokens. Errors share one JSON shape with stable codes. Lists use opaque cursors. The OpenAPI 3.1 source is `internal/httpapi/openapi.json`, served at `/api/openapi.json`.

PostgreSQL stores repositories, users/sessions, runs, samples, comparisons, findings, jobs and GitHub check state. Numbered migrations are embedded and applied transactionally. A binary refuses a database newer than itself.

## Security boundary

Pull-request code is untrusted. Dependency fetching is separate from measurement. Measurement containers have no network, a read-only root filesystem, no capabilities, `no-new-privileges`, bounded CPU/memory/processes and a non-root user. Containers are removed on success, error and cancellation; a stable label lets startup prune orphans.

Fork runs wait for a maintainer with write access to add `perfgo:run` (the legacy label is also accepted). Webhooks require a valid HMAC. Private repository tokens are short-lived, repository-scoped and passed through Git configuration rather than command lines or files.

The worker drives the host Docker through its socket; this is powerful and must be protected as root-equivalent access ([ADR 0006](adr/0006-host-docker.md)). See [operations](operations.md) for deployment and [development](development.md) for checks.
