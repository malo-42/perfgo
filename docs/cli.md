# CLI

## Install

Install Go (the version in `go.mod` or newer) and Git, then:

```sh
go install github.com/malo-42/perfgo/v2/cmd/perfgo@latest
perfgo version
```

Linux and macOS archives for amd64 and arm64 are attached to [releases](https://github.com/malo-42/perfgo/releases). Windows is supported through WSL; the CLI uses Unix process groups.

## Compare versions

Run from anywhere inside a Go module in a Git repository:

```sh
perfgo compare [options] [base] [head]
```

| Arguments | Comparison |
| --- | --- |
| none | `HEAD` vs `.` (working tree, including untracked files) |
| `main` | `main` vs `.` |
| `v1.2.0 HEAD` | two Git revisions |
| `main...feature` | merge base vs `feature` |
| `pr:123` | pull-request base vs head, fetched from `origin` |

Commits use temporary worktrees; `.` uses a temporary copy. Cleanup runs on errors, cancellation and closed output pipes.

### Options

| Option | Default | Meaning |
| --- | --- | --- |
| `-count` | `10` | alternating rounds per version, from 4 to 20 |
| `-bench` | `.` | regular expression selecting benchmarks |
| `-benchtime` | Go default | duration or iteration count, such as `1s` or `100x` |
| `-cpu` | unset | `GOMAXPROCS` and `-test.cpu` |
| `-pkg` | `./...` | package patterns relative to the current directory |
| `-alpha` | `0.05` | significance level |
| `-threshold` | `5` | minimum median change in percent |
| `-timeout` | `10m` | timeout of each benchmark run |
| `-why` | `true` | find probable causes of regressions |
| `-json` | `false` | JSON instead of a table |
| `-markdown` | `false` | Markdown suitable for a pull request |

Exit codes: `0` no regression, `1` at least one regression, `2` usage or execution error, `130` interrupted.

## Read the result

There is one row per package, benchmark and unit (`ns/op`, `B/op`, `allocs/op`, or custom units). `BASE` and `HEAD` are medians with exact 95% confidence intervals. `P` is the two-sided Mann–Whitney p-value.

- `regression` / `improvement`: significant and beyond the threshold.
- `negligible`: significant but below the threshold.
- `~`: no significant difference.
- `?`: the test could not decide; JSON includes a note.
- `modified`: the benchmark or its testdata changed, so the comparison is unreliable.

Alternation reduces time drift but does not eliminate noisy shared machines. Treat `allocs/op` as the most stable signal and repeat timing-sensitive comparisons with more rounds.

## Explain a regression

By default, `compare` ranks at most three clues per regression:

- escape-analysis and inlining decisions that changed;
- functions whose own CPU-time or allocated-object share increased.

Every clue includes its evidence. These are probable causes, not proofs. Use `-why=false` to skip this work.

Inspect the evidence directly:

```sh
perfgo compiler [-pkg ./...] [-json] [base] [head]
perfgo profile -bench ParseKV [-pkg .] [-benchtime 1s] [-top 5] [base] [head]
```

`compiler` diffs compiler decisions. `profile` compares CPU and allocation profiles for one benchmark; `-bench` omits the `Benchmark` prefix and `-N` suffix.

## Publish a report

In GitHub Actions:

```sh
perfgo compare -markdown "$BASE...$HEAD" > report.md
perfgo comment -file report.md
```

`comment` reads `GITHUB_TOKEN`, `GITHUB_REPOSITORY`, `GITHUB_EVENT_PATH` and optionally `GITHUB_API_URL`. It creates or updates the single marked perfgo comment and prints its URL. The [Action](github.md#github-action) automates this flow.
