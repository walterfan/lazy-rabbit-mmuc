# 08. Build, Release, and Publish

<!-- maintained-by: human+ai -->

## Local build & run

```bash
make build              # go build ./cmd/... ./internal/...
make run                # run backend on :8750
make frontend-build     # build the Vue SPA into frontend/dist
./start.sh              # build frontend + backend, run in background at :8750
./start.sh --tls        # HTTPS/WSS (auto self-signed certs)
./stop.sh               # stop the background server
```

`start.sh` builds the frontend (unless `SKIP_FRONTEND=1`), builds the backend
binary, then runs it (foreground with `-f`, else background with a pidfile and a
`/healthz` readiness probe).

## Quality gate (local == CI)

```bash
make verify         # backend: fmt, vet, build, tidy-check, lint (depguard), race+coverage
make frontend-verify   # eslint + prettier --check + vue-tsc + vitest
make verify-all     # verify + frontend-verify + e2e (Playwright)
```

- **Coverage floor**: `COVER_MIN ?= 70` (override, e.g. `make verify COVER_MIN=80`).
- **`tidy-check`** fails if `go.mod`/`go.sum` drift — keep dependency changes
  intentional.
- **`lint`** runs `golangci-lint` including `depguard` layer boundaries.

## Makefile targets (reference)

`build`, `run`, `run-frontend`, `dev`, `stop`, `fmt`, `vet`, `lint`, `lint-new`,
`test`, `cover`, `tidy-check`, `verify`, `verify-new`, `verify-all`,
`frontend-build`, `frontend-lint`, `frontend-typecheck`, `frontend-test`,
`frontend-verify`, `e2e` (via `ensure-playwright`), `loadtest`, `clean`, `help`,
and dependency helpers (`ensure-frontend-deps`, `ensure-golangci-lint`,
`ensure-playwright`).

## Packaging (Docker)

Multi-stage `deploy/Dockerfile` builds the frontend and backend into one small
image that serves both.

```bash
docker build -f deploy/Dockerfile -t lazy-rabbit-mmuc:latest .
docker run --rm -p 8750:8750 lazy-rabbit-mmuc:latest
docker compose -f deploy/docker-compose.yaml up --build   # HTTP
```

The image sets `ADDR=:8750`, exposes `8750`, and includes a `wget /healthz`
healthcheck. Compose also publishes the audio `UDP_MUX_PORT` (default `7881/udp`).

## Kubernetes

```bash
kubectl apply -f deploy/k8s/deployment.yaml
kubectl apply -f deploy/k8s/service.yaml
kubectl apply -f deploy/k8s/ingress.yaml   # optional HTTPS via ingress
```

- `containerPort` / `ADDR` are `8750`; a `media` UDP port (`7881`) is exposed for
  SRTP audio.
- **`replicas: 1`** is required — room/occupant/SFU state is in-memory per pod.
- See `deploy/README.md` for TLS options, TURN, and the single-pod SFU constraint.

## Release notes / changelog

There is no automated release pipeline configured in the repo today. Track
code/feature changes in a `CHANGELOG.md` at the repo root; track PKB doc changes
in `man/CHANGELOG.md`. `git log --oneline` is the source for drafting release
notes. `[NEEDS INPUT: adopt a tagged-release + CI publish process if/when the
project ships versioned artifacts]`.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
