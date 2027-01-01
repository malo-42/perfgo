# Changelog

Notable changes, following [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [2.0.1] - 2027-01-01

### Changed

- Renamed the project, Go module, CLI, archives, container images and dashboard to `perfgo`.
- Renamed configuration to `PERFGO_*`, metrics to `perfgo_*`, cookies to `perfgo_session`/`perfgo_oauth`, check runs to `perfgo`, and the approval label to `perfgo:run`.
- Consolidated the documentation into concise English guides and renamed the ADRs.
- Existing `BENCHWATCH_*` variables, `benchwatch:run` labels and report markers remain accepted. Persistent database, volume, publication-lock and sandbox-label identifiers remain stable to protect existing installations.

### Fixed

- Report truncation no longer panics on small limits and preserves valid UTF-8.
- HTTP response writers now forward only the first `WriteHeader` call.

## [1.0.2] - 2026-12-16

### Added

- GitHub Marketplace listing and a movable `v1` Action tag.
- User and contributor documentation.

### Fixed

- Release-note links now point to files at the released tag.

## [1.0.1] - 2026-12-16

### Fixed

- Go installation checksum verification and WSL Node.js detection.
- Docker Hub mirrors and Go version selection in GitHub Actions.

## [1.0.0] - 2026-12-16

### Added

- Self-hosted GitHub App, API, PostgreSQL queue, Docker workers and dashboard.
- Check runs, pull-request comments, OAuth sign-in and live server-sent events.
- Health checks, Prometheus metrics, pprof endpoints and Compose deployment.
- Embedded SQL migrations, generated store queries and OpenAPI client.
- CI, vulnerability scanning, multi-architecture images and release archives.

### Security

- Untrusted benchmarks run without network, as a non-root user, with a read-only filesystem, no capabilities and bounded CPU, memory and processes.
- Updated Go and OpenTelemetry to releases without known reachable vulnerabilities.

## [0.2.0] - 2026-12-16

### Added

- Regression explanations from compiler decisions and profiles.
- Modified-benchmark and coverage guards.
- Pull-request comparisons, Markdown reports, comments and the composite Action.
- Compiler-decision and CPU/allocation profile comparisons.

### Fixed

- Temporary versions are removed when output pipes close or execution is interrupted.

## [0.1.0] - 2026-12-16

### Added

- Alternating benchmark comparison with table and JSON reports.
- Git worktrees, timeouts, process-group cleanup and meaningful exit codes.
- Median, exact confidence intervals and exact Mann–Whitney U test.

[Unreleased]: https://github.com/malo-42/perfgo/compare/v2.0.1...HEAD
[2.0.1]: https://github.com/malo-42/perfgo/compare/v1.0.2...v2.0.1
[1.0.2]: https://github.com/malo-42/perfgo/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/malo-42/perfgo/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/malo-42/perfgo/compare/v0.2.0...v1.0.0
[0.2.0]: https://github.com/malo-42/perfgo/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/malo-42/perfgo/releases/tag/v0.1.0
