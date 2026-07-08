# AGENTS.md — lazy-rabbit-mmuc

Simple multi-user chat (MUC-style) with real-time text over WebSocket. Go + Gin
backend, Vue 3 + Vite + Tailwind frontend. Audio talk is implemented via a
server-side WebRTC/Pion SFU (`internal/sfu/`), signaled over the same WebSocket.
Specs live in `openspec/changes/`.

## Context Map
- `cmd/server/` — program entrypoint; wiring only, no business logic
- `internal/domain/` — pure chat rules: Room, Occupant, Message, RoomRegistry,
  validation, password/roles/sequence. No web framework imports.
- `internal/transport/` — Gin routes, WebSocket upgrade, JSON envelope protocol,
  the per-room actor hub, and per-connection read/write loops.
- `internal/sfu/` — Pion WebRTC audio SFU: shared `webrtc.API` (Opus, UDP mux)
  and per-room peer connections that forward audio between occupants. All
  WebRTC/Pion code lives here (never in `domain`; enforced by depguard).
- `internal/metrics/` — Prometheus collectors (rooms, occupants, messages, conns,
  audio publishers/forwarded/negotiations)
- `frontend/` — Vue 3 app: entry screen (room number + name + optional password)
  and chat screen (occupant list + messages)

## Commands
- Build: `make build` (`go build ./...`)
- Test (race + coverage): `make test`
- Lint / boundaries: `make lint` (`golangci-lint run`, incl. depguard)
- Full backend gate: `make verify`
- Frontend gate: `cd frontend && npm run verify`
- Everything (backend + frontend + E2E): `make verify-all`
- Single test: `go test -race -run TestMessageOrdering ./internal/transport/...`
- Run serving both frontend + backend: `./start.sh` (foreground: `./start.sh -f`)
- Run over HTTPS/WSS: `./start.sh --tls` (auto-generates self-signed certs)
- Generate TLS certs only: `./generate-certs.sh` (writes `certs/server.{crt,key}`)
- Stop it: `./stop.sh`
- Container image: `docker build -f deploy/Dockerfile -t lazy-rabbit-mmuc .`
- Compose: `docker compose -f deploy/docker-compose.yaml up --build`
- Kubernetes: `kubectl apply -f deploy/k8s/` (see `deploy/README.md`)

## Harness Rules
- Do not fabricate packages, functions, or command output; say when unsure.
- Ask before changing behavior/interfaces/protocol shape.
- Small, surgical diffs; follow existing style; no unrelated refactors.
- Prove completion: run `make verify` and report results before claiming done.

## Project Rules (Go, learned the hard way)
- Errors: wrap with `fmt.Errorf("...: %w", err)`; never `_ = err`. No `panic`
  in library code (only `main`/init "can't start" cases).
- Concurrency: room state is owned by a single hub goroutine; connection
  goroutines communicate via channels only. **All socket writes go through the
  one writer goroutine** — gorilla/websocket forbids concurrent writes.
  Every goroutine has a clear exit path. Tests run under `-race`.
  **Pion callbacks (OnTrack/OnICECandidate/…) run on Pion goroutines** — they
  must never touch hub state or the socket directly; bridge them onto the hub
  via `h.cmds` and let the single writer emit (see `newHub` in `hub.go`).
- Boundaries: `domain` must not import `gin`/`net/http`/`pion/webrtc`. Enforced
  by depguard. All WebRTC/Pion code lives in `internal/sfu/`.
- Protocol: one JSON `Envelope` type; unknown/reserved types return an `error`
  envelope without dropping the connection.
- Deps: prefer the standard library; new deps need a reason. Run `go mod tidy`;
  the `go.mod`/`go.sum` diff must be intentional.

## Standard Pattern
Before extending the flow, read `internal/transport/conn.go` `serveConn()`:
read loop validates → sends a command to the hub → hub mutates domain and
broadcasts → single writer goroutine emits to the socket.

## Keeping Current
Add a rule here whenever the same AI mistake is corrected twice; delete stale
rules to keep this file short enough to actually read.
