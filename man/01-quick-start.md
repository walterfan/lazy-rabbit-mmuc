# 01. Quick Start

<!-- maintained-by: human+ai -->

Shortest path from a clean checkout to a running chat with two people talking.

## Prerequisites

- **Go 1.26+**
- **Node 22+** (for the frontend build)
- **golangci-lint** (auto-installed by `make lint` if missing)
- For Sphinx PKB docs only: Python 3.10+ and Poetry

## Run everything (backend serves the built frontend)

```bash
./start.sh            # build frontend + backend, run in background at :8750
./start.sh -f         # run in the foreground (Ctrl-C to stop)
./stop.sh             # stop it
# open http://localhost:8750/
```

Useful overrides:

```bash
ADDR=:9090 ./start.sh          # change listen port
SKIP_FRONTEND=1 ./start.sh     # reuse an existing frontend/dist (skip npm build)
```

## HTTPS / WSS (required for audio/microphone)

Browsers only allow `getUserMedia` (mic) in a secure context, so use TLS to test
audio end to end:

```bash
./start.sh --tls               # HTTPS/WSS at https://localhost:8750/ (auto self-signed cert)
./generate-certs.sh            # generate certs only -> certs/server.{crt,key}
```

The frontend automatically uses `wss://` when the page is served over `https:`.

## Local development (hot reload)

```bash
make run            # backend on :8750
make run-frontend   # Vite dev server on :5173 (proxies /ws, /api, /metrics to :8750)
make dev            # both together
# open http://localhost:5173/
```

## First success: two people talk

1. `./start.sh --tls` and open `https://localhost:8750/` in two browser windows
   (accept the self-signed cert once).
2. In both, enter the **same room number** (6–9 digits) and different names, then
   **Join** — or open `https://localhost:8750/rooms/111222` to prefill the room.
3. Type messages — they appear in real time in both windows.
4. Click **Join Audio** in each window and grant microphone permission; speak.
   Use **Mute / Unmute** to toggle your mic.

## Verify your setup

```bash
make verify         # backend gate: fmt, vet, build, tidy-check, lint, race+coverage
make frontend-verify   # eslint + prettier + vue-tsc + Vitest
make verify-all     # everything above + Playwright E2E
```

## Common gotcha

`zsh: killed ./start.sh` usually means the OS out-of-memory-killed the frontend
build (`vue-tsc` + Vite spike to ~1–2 GB). Free memory or use
`SKIP_FRONTEND=1 ./start.sh` after a manual `cd frontend && npm run build`. Also
kill orphaned servers holding the port: `lsof -ti :8750 | xargs kill -9`. See
[10. Runbook](10-runbook.md).

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
