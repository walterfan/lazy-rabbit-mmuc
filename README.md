# lazy-rabbit-mmuc

Simple **multi-user chat** (XMPP-MUC-style rooms) with real-time text over
WebSocket. Go + Gin backend, Vue 3 + Vite + Tailwind frontend, shipped as a
single artifact — the backend also serves the built frontend.

Group **audio talk** is delivered by a server-side WebRTC/Pion SFU signaled over
the same WebSocket. See `docs/phase2-webrtc-sfu.md`.

📚 **Full docs:** the [Project Knowledge Base in `man/`](man/index.md) covers
architecture, protocol, workflows, testing, and ops.

## Features

- Join a room by **room number** + a **name** (unique per room); first joiner is
  the host and may set an **optional room password**.
- Real-time text chat with server-assigned ordering and live presence.
- **Audio talk**: any occupant can Join Audio (mic) and hear the others via a
  server-side Pion SFU; client-side mute; per-occupant audio indicator.
- Occupant list with owner/participant roles; empty rooms are auto-cleaned.
- Prometheus metrics at `/metrics`; health at `/healthz`.
- HTTP or **HTTPS/WSS** (cert-gated; required in the browser for audio/mic).

## Architecture

The system is a single Go binary that serves both the JSON/WebSocket API and the
built Vue frontend, plus a server-side WebRTC SFU for audio. It is organized in
strict layers with a **pure domain core** that has no framework or transport
imports (enforced by `depguard`).

### Package layout

```
cmd/server/         program entrypoint — wiring only, no business logic
internal/domain/    pure chat rules: Room, Occupant, Message, RoomRegistry,
                    validation, roles, passwords, sequence numbers (no web/pion imports)
internal/transport/ Gin routes, WebSocket upgrade, the JSON Envelope protocol,
                    the per-room actor hub, per-connection read/write loops
internal/sfu/       Pion WebRTC audio SFU: shared webrtc.API (Opus + UDP mux)
                    and per-room peer connections that forward audio between occupants
internal/auth/      accounts: signup/login, SQLite user store, JWT issue/verify
internal/metrics/   Prometheus collectors (rooms, occupants, messages, connections,
                    audio publishers/forwarded/negotiations)
internal/bdd/       godog BDD features + step definitions
frontend/           Vue 3 + Vite + Tailwind SPA (entry screen, chat screen,
                    auth/settings views; useChat / useAuth composables)
deploy/             Dockerfile, docker-compose, and Kubernetes manifests
```

### Layer responsibilities & boundaries

- **`domain`** owns the rules with no knowledge of HTTP, WebSockets, or WebRTC.
  A `Room` holds its occupants, monotonic message sequence, and a bounded
  message history; it is *not* concurrency-safe on its own — the hub serializes
  access. `RoomRegistry` is an interface (in-memory `MemRegistry` today; the
  seam for a future shared/persistent store).
- **`transport`** adapts the outside world to the domain: Gin HTTP routes, the
  WebSocket upgrade, the single `Envelope` JSON type, and the per-room **hub**
  actor. It never puts business logic in handlers.
- **`sfu`** contains *all* Pion/WebRTC code. The hub calls into it; media never
  crosses into `domain`. Depguard forbids `gin`, `net/http`, `gorilla/websocket`,
  and `pion/webrtc` from `internal/domain/**`.
- **`auth`** is optional (guests allowed by default). When enabled it issues a
  JWT on login that the client presents on `join`.

### Runtime component diagram

```mermaid
flowchart TD
    subgraph Browser["Browser — Vue SPA (useChat)"]
        WS["WebSocket client"]
        PC["RTCPeerConnection<br/>(1 Opus mic track)"]
    end

    subgraph Server["Go binary (cmd/server)"]
        GIN["Gin server<br/>/ws · /api/* · /metrics · /healthz · static SPA"]
        CONN["serveConn (per connection)<br/>read loop + single writeLoop"]
        HUB["Room hub actor<br/>(1 goroutine per room)<br/>owns domain.Room"]
        SFU["internal/sfu RoomSFU<br/>(Pion peer connections,<br/>RTP fan-out)"]
        AUTH["internal/auth<br/>JWT + SQLite users"]
    end

    WS -- "WSS: JSON Envelope<br/>(join/message/presence/webrtc-*)" --> GIN
    PC -. "WebRTC / SRTP<br/>Opus audio over UDP" .-> SFU
    GIN -- upgrade --> CONN
    CONN -- "hubCmd (channel)" --> HUB
    HUB -- "Envelope on send chan" --> CONN
    HUB -- "offer/answer/ICE" --> SFU
    SFU -. "callbacks bridged via cmds" .-> HUB
    GIN --> AUTH
```

Solid arrows are the WebSocket/JSON control plane; dotted arrows are the WebRTC
media/signaling-callback plane. Text and audio share the same `/ws` connection
for signaling, but audio *media* flows peer-to-server over UDP, never through the
`Envelope`.

### Request / data flow (text)

Follow `internal/transport/conn.go` `serveConn()`:

1. **Read loop** reads one `Envelope`, validates it (identity, room-number rule,
   name, password), and turns it into a `hubCmd` sent on the hub's `cmds` channel.
2. **Hub actor** — a single goroutine per room — mutates `domain.Room` (join,
   leave, message → sequence + history) and fans the result out by pushing
   `Envelope`s onto each connection's `send` channel.
3. **Writer goroutine** (`writeLoop`, one per connection) is the *only* code that
   writes to the socket. This satisfies gorilla/websocket's "no concurrent
   writes" rule.

So the invariant is: **read loop validates → hub mutates domain and broadcasts →
single writer emits**. Connection goroutines never touch room state directly and
never write to the socket directly — they communicate through channels only.

### Concurrency model

- Each room has exactly one hub goroutine that owns all of that room's mutable
  state; there are no locks around `domain.Room`.
- Each connection has one read loop and one writer goroutine; the `send` channel
  bridges hub → writer with bounded buffering (slow clients are dropped as a
  backpressure policy).
- **Pion callbacks** (`OnTrack`, `OnICECandidate`, `OnConnectionStateChange`)
  run on Pion-managed goroutines. They never touch hub state or the socket
  directly — instead they post commands back onto the hub's `cmds` channel, and
  the single writer emits any resulting signaling. All of this runs clean under
  `go test -race`.

### Audio path (WebRTC / Pion SFU)

Signaling (`webrtc-offer` / `-answer` / `-ice`) reuses the **same** WebSocket and
`Envelope` type, routed through the hub to `internal/sfu`. Audio **media** does
not travel on the WebSocket — each browser opens one `RTCPeerConnection` and
publishes a single Opus track over SRTP/UDP to the server SFU, which selectively
forwards it to the other occupants of the room (an SFU, not a mesh). When a new
publisher joins, the server renegotiates existing peers so everyone hears the
newcomer. All SRTP flows over a single muxed UDP port (`UDP_MUX_PORT`); STUN/TURN
are configurable and advertised to the browser via `/api/settings`.

### State & lifecycle

State is **in-memory per process** (ephemeral chat): rooms live only while
occupied and are auto-removed when the last live connection leaves, releasing
their history and any SFU peer connections. The only persisted data is the
optional SQLite **user store** for accounts. Horizontal scaling is therefore a
non-goal today — see the deployment scaling note.

## Prerequisites

- Go 1.26+
- Node 22+ (for the frontend)
- `golangci-lint` (auto-installed by `make lint` if missing)

## Quick start

### Run everything (backend serves the built frontend)

```bash
./start.sh            # build frontend + backend, run in background at :8750
./start.sh -f         # run in the foreground (Ctrl-C to stop)
./stop.sh             # stop it
# open http://localhost:8750/
```

Options: `ADDR=:9090 ./start.sh`, `SKIP_FRONTEND=1 ./start.sh` (reuse an
existing `frontend/dist`).

### HTTPS / WSS

TLS is cert-gated. `--tls` auto-generates a self-signed cert (with
localhost/127.0.0.1 SANs) if one is missing:

```bash
./start.sh --tls                 # HTTPS/WSS at https://localhost:8750/
./generate-certs.sh              # generate certs only -> certs/server.{crt,key}
TLS_CERT=certs/server.crt TLS_KEY=certs/server.key ./start.sh   # use existing certs
```

The frontend automatically uses `wss://` when the page is served over `https:`.

### Local development (hot reload)

```bash
make run            # backend on :8750
make run-frontend   # Vite dev server on :5173 (proxies /ws and /metrics)
# or both together:
make dev
# open http://localhost:5173/
```

## Configuration

| Env                     | Default           | Purpose                                                       |
| ----------------------- | ----------------- | ------------------------------------------------------------- |
| `ADDR`                  | `:8750`           | Listen address                                                |
| `STATIC_DIR`            | `frontend/dist`   | Built frontend directory to serve                             |
| `TLS_CERT`              | *(empty)*         | Cert path; set with `TLS_KEY` for HTTPS                       |
| `TLS_KEY`               | *(empty)*         | Key path; set with `TLS_CERT` for HTTPS                       |
| `ALLOW_GUESTS`          | `true`            | Allow unauthenticated (guest) joins; `false` requires login   |
| `ENFORCE_ROOM_PASSWORD` | `false`           | Require every room to have a password                         |
| `ROOM_PASSWORD_RULE`    | `alphanumeric`    | Room password charset: `digits` or `alphanumeric` (len 6–9)   |
| `JWT_SECRET`            | *(ephemeral)*     | HS256 signing secret; **required** when `ALLOW_GUESTS=false`  |
| `USER_DB_PATH`          | `./data/users.db` | SQLite user store path (needs a writable/mounted directory)   |
| `STUN_URLS`             | *(google STUN)*   | Comma-separated STUN URLs for audio ICE                       |
| `TURN_URLS`             | *(empty)*         | Comma-separated TURN URLs (symmetric NAT); +`TURN_USERNAME`/`TURN_CREDENTIAL` |
| `UDP_MUX_PORT`          | *(ephemeral)*     | Single UDP port for SRTP audio media (SFU)                    |

Room numbers are always 6–9 digits. Accounts (signup/login) are stored in the
SQLite user DB and survive restarts; login issues a JWT the client presents on
join. When guests are disabled, a valid token is required and the occupant name
comes from the token. The room host can kick occupants.

## Protocol

A single WebSocket at `/ws` carries a JSON `Envelope` for presence, roster,
control, and text. Types: `join`, `leave`, `presence`, `message`, `roster`,
`history`, `error`, plus audio signaling `webrtc-offer` / `webrtc-answer` /
`webrtc-ice`. Audio **media** flows over WebRTC/SRTP to the Pion SFU (never
through the envelope); only SDP/ICE metadata uses the envelope. Text always
stays on the WebSocket (never a DataChannel) so the server keeps ownership of
ordering, presence, and metrics. Unknown types return an `error` without
dropping the connection.

## Testing & quality gate

Local and CI share the same targets, so "green locally, red in CI" disputes go
away.

```bash
make verify        # backend gate: fmt, vet, build, tidy-check, lint, race+coverage
make frontend-verify   # eslint + prettier + vue-tsc + Vitest
make e2e           # Playwright end-to-end (boots backend + frontend)
make verify-all    # everything above
make loadtest      # MDD load check against a running server
```

The backend has table-driven unit tests, godog BDD features
(`internal/bdd/features/`), and in-process WebSocket integration tests. See
`docs/mdd-targets.md` for the metrics-driven acceptance targets.

## Deployment (Docker / Kubernetes)

The multi-stage `deploy/Dockerfile` builds the frontend and backend into one
small image that serves both.

```bash
# Docker
docker build -f deploy/Dockerfile -t lazy-rabbit-mmuc:latest .
docker run --rm -p 8750:8750 lazy-rabbit-mmuc:latest

# docker compose (HTTP)
docker compose -f deploy/docker-compose.yaml up --build

# docker compose (HTTPS/WSS): generate ./certs first, then
TLS_CERT=/certs/server.crt TLS_KEY=/certs/server.key \
  docker compose -f deploy/docker-compose.yaml up --build

# Kubernetes
kubectl apply -f deploy/k8s/deployment.yaml
kubectl apply -f deploy/k8s/service.yaml
kubectl apply -f deploy/k8s/ingress.yaml   # optional HTTPS via ingress
```

**Scaling note:** room/occupant state is in-memory per pod, so chat is only
consistent within a single pod — keep `replicas: 1` until a shared
`RoomRegistry` (e.g. Redis) is added. Full details in `deploy/README.md`.

## Knowledge Base (`man/`)

A structured, AI-readable Project Knowledge Base lives under [`man/`](man/index.md).
It documents architecture, protocol, workflows, conventions, testing, and ops so
both people and AI agents can navigate and change the code safely.

Start here:

- [Overview](man/00-overview.md) · [Quick Start](man/01-quick-start.md) ·
  [Architecture (C4)](man/02-architecture.md) · [Repository Map](man/04-repo-map.md)
- [Data & API / Protocol](man/05-data-and-api.md) · [Workflows](man/06-workflows.md) ·
  [Conventions](man/07-conventions.md)
- [Build](man/08-build.md) · [Testing](man/09-testing.md) ·
  [Runbook](man/10-runbook.md) · [Observability](man/11-observability.md)
- [How to use these docs for AI](man/ai-guide.md) ·
  [FAQ](man/appendix-01-faq.md) · [Glossary](man/appendix-02-glossary.md)
- Decisions: [ADRs](man/adr/index.md) (e.g.
  [server-side SFU](man/adr/0001-server-side-sfu-for-audio.md),
  [single muxed UDP port](man/adr/0002-single-muxed-udp-port.md))

## Project docs

- [`man/`](man/index.md) — Project Knowledge Base (architecture, protocol, workflows, ops)
- `AGENTS.md` — contributor/agent onboarding and project rules
- `openspec/changes/` — spec-driven change proposals (`text-chat-muc`,
  `message-history-presence`, `webrtc-audio-pion`)
- `docs/mdd-targets.md` — metrics-driven acceptance targets
- `docs/phase2-webrtc-sfu.md` — audio (Pion SFU) design and how to run
- `deploy/README.md` — deployment details
