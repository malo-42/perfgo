# GitHub integration

## GitHub Action

The root `action.yml` is a composite Action. It builds `./cmd/perfgo`, compares the pull request and updates one comment; no server is required.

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
        with:
          count: "12"
          args: -bench Parse -pkg ./internal/...
```

`fetch-depth: 0` is required so both revisions are available. Inputs:

| Input | Default | Meaning |
| --- | --- | --- |
| `count` | `10` | Alternating rounds, passed to `-count` |
| `args` | empty | Extra `compare` options, split on spaces without quotes |
| `token` | `${{ github.token }}` | Token used to publish the comment |

Pin `@v1`, an exact tag or a full commit SHA. The report also appears in the job summary. A regression fails the job even if a fork’s read-only token prevents publication. Inputs reach the script through environment variables, not script interpolation.

The hidden marker is now `<!-- perfgo -->`. Existing `<!-- benchwatch -->` comments are updated rather than duplicated.

## GitHub App

The optional App measures pull requests and default-branch pushes on your infrastructure, publishes checks/comments and provides dashboard sign-in.

### Create the App

Under **Settings → Developer settings → GitHub Apps → New GitHub App**:

| Field | Value |
| --- | --- |
| Homepage URL | `PERFGO_PUBLIC_URL` |
| Callback URL | `PERFGO_PUBLIC_URL/auth/callback` |
| Webhook URL | `PERFGO_PUBLIC_URL/webhooks/github` |
| Webhook secret | Long random value, such as `openssl rand -hex 32` |
| SSL verification | Enabled |
| Installation | Only your account unless others will install it |

Repository permissions:

| Permission | Access | Purpose |
| --- | --- | --- |
| Checks | Read & write | Create and update check runs |
| Contents | Read | Fetch private code and receive pushes |
| Metadata | Read | Repository data and collaborator permission |
| Pull requests | Read & write | Receive events and publish comments |

Subscribe to **Pull request** and **Push**. Installation events are sent automatically. Generate a client secret and private key, then install the App on the repositories to measure.

### Configure the App

| Variable | API | Worker | Value |
| --- | --- | --- | --- |
| `PERFGO_GITHUB_CLIENT_ID` | yes | yes | Client ID (`Iv23…`) |
| `PERFGO_GITHUB_CLIENT_SECRET` | yes | no | OAuth client secret |
| `PERFGO_GITHUB_WEBHOOK_SECRET` | yes | no | At least 16 characters |
| `PERFGO_GITHUB_PRIVATE_KEY` | no | one of two | PEM inline; escaped `\n` is accepted |
| `PERFGO_GITHUB_PRIVATE_KEY_FILE` | no | one of two | PEM path |
| `PERFGO_GITHUB_API_URL` | optional | optional | `https://api.github.com` |
| `PERFGO_GITHUB_URL` | optional | optional | `https://github.com` |

Configuration must be complete. Without a client ID, GitHub routes answer `503` and workers do not publish. The API logs the callback and webhook URLs at startup.

### Runs and approvals

- Pull-request opens, reopens and synchronizes create a run against the merge base; obsolete unstarted runs are cancelled.
- Pushes to the default branch build benchmark history against the previous commit.
- Repeated deliveries are idempotent.
- Each run gets a `perfgo` check. Compilation/measurement failures are `neutral`; only detected regressions fail the check.
- A done pull-request run updates one marked comment. An older run cannot overwrite a newer report.

Untrusted fork code waits for approval. A maintainer adds `perfgo:run`; the worker verifies that the sender has `write` or `admin`, then queues that commit. `benchwatch:run` remains accepted. Each new commit needs a new approval: remove and re-add the label after reviewing it.

Publication runs in retryable worker jobs, not in webhook handlers. A digest and PostgreSQL advisory lock prevent duplicate checks/comments during retries and concurrent workers.

### Dashboard sign-in

`/auth/login` uses OAuth with PKCE. The short-lived `perfgo_oauth` cookie holds state and verifier; a successful callback creates a `perfgo_session` cookie. User tokens are not stored. GitHub `admin` maps to dashboard `admin`, `maintain`/`write` to `write`, and `triage`/`read` to `read`. Permissions refresh at each sign-in.

### Troubleshooting

| Symptom | Check |
| --- | --- |
| `401 invalid signature` | Webhook secret matches the App |
| `503` on webhooks/sign-in | Complete GitHub configuration and PostgreSQL readiness |
| No check run | Worker App configuration and Checks permission |
| Fork remains waiting | Maintainer adds `perfgo:run` after reviewing the commit |
| Comment cannot be published | `pull-requests: write`; fork tokens may be read-only |
| `unknown revision` in Action | `actions/checkout` uses `fetch-depth: 0` |

See [architecture](ARCHITECTURE.md) for the security boundary and [operations](operations.md) for deployment.
