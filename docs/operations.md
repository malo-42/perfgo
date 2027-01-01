# Deployment and operations

## Start locally

Requirements: Linux with Docker Engine and Compose, at least 2 CPUs and 4 GiB RAM. Each measurement defaults to a 2 GiB container.

```sh
git clone https://github.com/malo-42/perfgo
cd perfgo
cp .env.example .env           # set POSTGRES_PASSWORD and DATABASE_URL
make up                        # docker compose up -d --build --wait
```

Open <http://localhost:8080>. The first start pulls `golang:1.27.5` for measurements. `make down` stops services without deleting volumes.

| Service | Purpose | Host port |
| --- | --- | --- |
| `db` | PostgreSQL 18 | `127.0.0.1:5432` |
| `api` | REST, webhooks, OAuth, dashboard | `127.0.0.1:8080`, admin `6060` |
| `worker` | Measurements and publication | admin `127.0.0.1:6061` |
| `caddy` | Optional HTTPS profile | `80`, `443` |
| `prometheus` | Optional monitoring profile | `127.0.0.1:9090` |

The API and worker apply embedded migrations at startup. Without a GitHub App, sign-in and publication are disabled; the rest remains usable.

## Configuration

`.env.example` lists the Compose settings. The binaries read `PERFGO_*`; `DATABASE_URL` is shared. Important settings:

| Variable | Default | Meaning |
| --- | --- | --- |
| `PERFGO_PUBLIC_URL` | `http://localhost:8080` | External origin, without a path |
| `PERFGO_LISTEN` | `127.0.0.1:8080` | Compose host publication, not a binary setting |
| `PERFGO_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `PERFGO_LOG_FORMAT` | `text` locally, `json` in images | Log encoding |
| `PERFGO_WORKERS` | `1` | Concurrent measurement jobs |
| `PERFGO_SANDBOX_CPUSET` | unset | CPUs available to measurements |
| `PERFGO_SANDBOX_MEMORY_MB` | `2048` | Memory per measurement, including swap |
| `PERFGO_JOB_TIMEOUT` | `30m` | Maximum measurement time |
| `PERFGO_DATA_DIR` | `/var/lib/perfgo` | Worker checkouts and caches |
| `PERFGO_SESSION_TTL` | `720h` | Dashboard session lifetime |
| `PERFGO_RATE_LIMIT`, `PERFGO_RATE_BURST` | `20`, `40` | Per-client API rate limit |
| `PERFGO_TRUST_PROXY` | `false` | Trust `X-Forwarded-For` from the reverse proxy |
| `PERFGO_ADMIN_ADDR` | `localhost:6060` / `6061` | Private admin server; `off` disables it |

GitHub settings are in [the GitHub guide](github.md#configure-the-app). Existing `BENCHWATCH_*` names are accepted as fallbacks; a non-empty `PERFGO_*` value takes precedence.

For additional binary settings, use `docker-compose.override.yml`. Keep `DATABASE_URL` and `POSTGRES_PASSWORD` synchronized; use URL-safe password characters.

## HTTPS and monitoring

Enable one or both profiles in `.env`:

```sh
COMPOSE_PROFILES=https,monitoring
PERFGO_DOMAIN=bench.example.com
PERFGO_PUBLIC_URL=https://bench.example.com
PERFGO_TRUST_PROXY=true
```

Point DNS at the server and open ports 80/443. Caddy obtains and renews the certificate. Prometheus scrapes both admin servers every 15 seconds, retains 30 days of metrics and evaluates `deploy/alerts.yml`. Notifications require an Alertmanager.

## Worker security

The worker mounts `/var/run/docker.sock` and creates sibling containers on the host; socket access is root-equivalent. Host and worker paths must match because the host Docker resolves bind mounts. Startup verifies this with a container.

Measured code never receives the socket. It runs as `PERFGO_SANDBOX_USER` (`65532:65532` in the image), never uid 0, without network or capabilities. A root worker refuses to start without an explicit unprivileged user. Docker Desktop may not share the required host paths; run the worker directly on Linux in that case.

## Admin, health and logs

The private admin server exposes:

- `GET /metrics`: Prometheus metrics;
- `GET /debug/pprof/`: CPU, heap, allocation, goroutine and trace profiles;
- `GET /healthz`: liveness;
- `GET /readyz`: readiness, including PostgreSQL and, for the worker, Docker.

The images use `api -healthcheck` and `worker -healthcheck`. Keep admin ports private.

Application metrics use the `perfgo_` prefix: HTTP requests/durations, event streams, jobs/durations, running jobs, queue state and oldest-ready time. Queue metrics are cluster-wide and repeated by each worker; use `max`, not `sum`.

```sh
docker compose ps
docker compose logs -f api worker
go tool pprof 'http://localhost:6060/debug/pprof/profile?seconds=30'
go tool pprof http://localhost:6061/debug/pprof/heap
```

Alerts cover unavailable services, waiting measurements, GitHub backlog, repeated job failures and API 5xx rates. Validate rule changes with `promtool check rules deploy/alerts.yml`.

## API and dashboard

The OpenAPI document is available at `/api/openapi.json`. `/api` requires the `perfgo_session` cookie, except the OpenAPI document and health routes. `GET /api/runs/{id}/events` streams run updates as server-sent events. Other GET paths serve the embedded dashboard.

## Backups

PostgreSQL contains all durable application data. Worker directories are disposable checkouts and caches.

```sh
docker compose exec -T db pg_dump -U benchwatch -Fc benchwatch > perfgo-$(date +%F).dump
```

To restore, stop `api` and `worker`, then:

```sh
docker compose exec -T db pg_restore -U benchwatch -d benchwatch \
  --clean --if-exists --single-transaction < perfgo-YYYY-MM-DD.dump
docker compose start api worker
```

## Upgrading from benchwatch

1. Back up PostgreSQL and keep the existing `.env` and private key.
2. From the old checkout, run `docker compose -p benchwatch down` **without `-v`**. This stops the old containers and frees their ports while preserving volumes.
3. Update the checkout and run `make up`.
4. Migrate `BENCHWATCH_*` to `PERFGO_*` when convenient; old values remain accepted, with new values taking precedence.
5. Update Action references from `malo-42/benchwatch` to `malo-42/perfgo`, metric queries from `benchwatch_*` to `perfgo_*`, and alert names.
6. Ask users to sign in again: session and OAuth cookies have new names.

The Compose project and images are named `perfgo`, but explicit volume names reuse the existing database, Caddy and Prometheus data. The PostgreSQL database/user, publication advisory-lock key and sandbox container label also remain stable. This avoids an empty database, split publication locks and orphaned old containers. Existing report comments and `benchwatch:run` approvals are recognized; new output uses `perfgo`.

A binary refuses a database migrated by a newer version. To roll back, restore the pre-upgrade backup rather than pointing an older binary at the newer schema.
