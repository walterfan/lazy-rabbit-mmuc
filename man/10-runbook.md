# 10. Runbook

<!-- maintained-by: human+ai -->

Practical fixes for local development and operation.

## Start / stop

```bash
./start.sh            # background at :8750 (pidfile + healthz probe)
./start.sh -f         # foreground (see logs live; Ctrl-C to stop)
./start.sh --tls      # HTTPS/WSS (needed for microphone/audio in the browser)
./stop.sh             # stop background server
```

Logs (background mode) go to `./.server.log`; pid to `./.server.pid`.

## Symptom → cause → fix

| Symptom | Likely cause | Fix |
|---------|--------------|-----|
| `zsh: killed ./start.sh` | OOM: `vue-tsc` + Vite frontend build spiked memory | Free RAM; or `cd frontend && npm run build` then `SKIP_FRONTEND=1 ./start.sh`; close heavy apps |
| `bind: address already in use` | Orphaned server still on the port | `lsof -ti :8750 \| xargs kill -9`; also `pkill -9 -f lazy-rabbit-mmuc`; then restart |
| `/rooms/111222` returns 404 | A stale/old server binary is serving | Kill orphans (above) and restart so the current `dist` + routes are served |
| Don't see "Join Audio" / Mute | Not joined yet (buttons are in-room), stale browser cache, or `audioEnabled=false` | Join a room first; hard-reload (`Cmd+Shift+R`); check `curl /api/settings` shows `audioEnabled: true` |
| "microphone permission denied" on Join Audio | Not a secure context (plain `http://`) | Run `./start.sh --tls` and use `https://localhost:8750/` |
| Audio connects but no sound across networks | NAT traversal without TURN | Configure `TURN_URLS` + credentials; ensure `UDP_MUX_PORT` reachable |
| UI changes not visible | Server serving an old `frontend/dist` | Rebuild frontend, restart server, hard-reload browser |
| `make verify` fails on tidy-check | Unintended `go.mod`/`go.sum` drift | `go mod tidy`, review the diff, commit intentionally |

## Diagnostics

```bash
curl -s http://localhost:8750/healthz                 # liveness
curl -s http://localhost:8750/api/settings | jq .     # policy + audio ICE config
curl -s http://localhost:8750/metrics | grep chat_    # chat/audio metrics
lsof -ti :8750                                         # who holds the port
```

Which JS bundle is actually served (detect stale dist):

```bash
curl -s http://localhost:8750/ | grep -o 'index-[A-Za-z0-9-]*\.js'
ls frontend/dist/assets/*.js | xargs -n1 basename
```

## Clean restart (kills orphans)

```bash
./stop.sh 2>/dev/null; lsof -ti :8750 | xargs kill -9 2>/dev/null; pkill -9 -f lazy-rabbit-mmuc
SKIP_FRONTEND=1 ./start.sh    # after a fresh `cd frontend && npm run build`
```

## TLS certs

```bash
./generate-certs.sh   # writes certs/server.{crt,key} with localhost/127.0.0.1 SANs
```

Trust the cert once in the browser (or accept the warning) for `wss://localhost`.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
