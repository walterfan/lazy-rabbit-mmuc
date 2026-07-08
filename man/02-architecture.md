# 02. Architecture

<!-- maintained-by: human+ai -->

The system is a single Go binary serving a JSON/WebSocket API and the built Vue
SPA, plus a server-side WebRTC SFU for audio. It is organized in strict layers
with a **pure domain core** (no framework/transport imports), enforced by
`depguard`.

This page follows the **C4 model**: Context → Container → Component → Code.

## C1 — Context

```mermaid
flowchart LR
    user["Room occupant<br/>(browser)"]
    host["Host / moderator"]
    op["Operator"]
    sys["lazy-rabbit-mmuc<br/>(chat + audio server)"]
    stun["STUN / TURN<br/>(ICE, optional)"]
    prom["Prometheus<br/>(scrapes /metrics)"]

    user -->|text + audio over WSS/WebRTC| sys
    host -->|kick, set password| sys
    op -->|config via env, deploy| sys
    sys -.->|ICE candidate discovery| stun
    prom -.->|scrape| sys
```

- **Occupants** join rooms to chat and talk. **Hosts** moderate (kick).
- **Operators** configure policy and audio connectivity via env vars and deploy
  the single artifact.
- **STUN/TURN** help WebRTC traverse NAT (STUN by default; TURN for symmetric NAT).
- **Prometheus** scrapes `/metrics`.

## C2 — Container

```mermaid
flowchart TD
    subgraph Browser["Browser — Vue 3 SPA"]
        spa["Entry / Chat / Auth / Settings views<br/>useChat, useAuth composables"]
    end
    subgraph Binary["Go binary (cmd/server)"]
        gin["Gin HTTP server<br/>/ws · /api/* · /metrics · /healthz · static SPA"]
        hub["Per-room hub actors<br/>(1 goroutine each)"]
        sfu["SFU (Pion WebRTC)<br/>per-room peer connections"]
        auth["Auth service<br/>JWT + SQLite user store"]
    end
    db[("SQLite users.db<br/>(accounts only)")]

    spa -->|"WSS: JSON Envelope"| gin
    spa -.->|"WebRTC/SRTP (Opus, UDP)"| sfu
    gin --> hub
    hub --> sfu
    gin --> auth
    auth --> db
```

Containers:

- **Vue SPA** — served as static assets by the same binary; one WebSocket + one
  `RTCPeerConnection` per user (`frontend/src/composables/useChat.ts`).
- **Gin server** — routes, WebSocket upgrade, settings/auth REST, metrics, static
  fallback (`internal/transport/server.go`, `cmd/server/main.go`).
- **Hub actors** — one goroutine per room owning `domain.Room`
  (`internal/transport/hub.go`).
- **SFU** — all Pion/WebRTC code (`internal/sfu/`).
- **Auth service** — accounts + JWT (`internal/auth/`), backed by SQLite.

## C3 — Component

```mermaid
flowchart TD
    conn["serveConn (per connection)<br/>read loop + single writeLoop<br/>internal/transport/conn.go"]
    hub["hub actor<br/>internal/transport/hub.go"]
    room["domain.Room / Occupant / Message<br/>internal/domain"]
    reg["RoomRegistry (MemRegistry)<br/>internal/domain/registry.go"]
    sfu["RoomSFU + peerState<br/>internal/sfu/room.go"]
    api["shared webrtc.API (Opus, UDP mux)<br/>internal/sfu/api.go"]
    metrics["Prometheus collectors<br/>internal/metrics"]

    conn -->|"hubCmd (channel)"| hub
    hub -->|"Envelope on send chan"| conn
    hub --> room
    hub --> reg
    hub -->|offer/answer/ICE| sfu
    sfu -.->|"callbacks bridged via cmds"| hub
    sfu --> api
    hub --> metrics
```

Key components and responsibilities:

- **`serveConn`** — validates inbound envelopes, converts them to `hubCmd`s, and
  owns the single writer goroutine (gorilla/websocket forbids concurrent writes).
- **`hub`** — the room actor: mutates `domain.Room`, broadcasts, drives the SFU,
  and bridges Pion callbacks back onto its own goroutine via `cmds`.
- **`domain.Room`** — occupants, monotonic sequence, bounded history; not
  concurrency-safe on its own (hub serializes access).
- **`RoomSFU`** — per-occupant peer connections and RTP fan-out.

## C4 — Code (selective)

The critical control path is `serveConn` → hub → single writer:

- `internal/transport/conn.go` — `serveConn()` read loop and `writeLoop()`.
- `internal/transport/hub.go` — `run()` command loop; handlers for join, leave,
  disconnect, message, kick, and `webrtc-*` signaling; `deliverTo` for
  peer-targeted delivery.
- `internal/transport/envelope.go` — the single `Envelope` type and all `Type*`
  constants.
- `internal/domain/room.go` — `Join`, `Leave`, `MarkOffline`, `NewMessage`,
  bounded `History`.
- `internal/sfu/room.go` — `HandleOffer`, `HandleAnswer`, `AddICECandidate`,
  RTP `pump`/fan-out, teardown; `internal/sfu/api.go` — `NewAPI` (Opus
  MediaEngine + `SetICEUDPMux`).

## Cross-cutting: concurrency & boundaries

- **Actor model**: one hub goroutine owns each room's mutable state; connection
  goroutines communicate only through channels; one writer goroutine per
  connection owns all socket writes.
- **Pion callbacks** run on Pion goroutines and must never touch hub state or the
  socket directly — they post commands onto `h.cmds`. Verified under `-race`.
- **Layer boundary**: `depguard` forbids `gin`, `net/http`, `gorilla/websocket`,
  and `pion/webrtc` from `internal/domain/**`. All WebRTC lives in `internal/sfu/`.

## C4 ↔ UML mapping

| C4 level | This project | Typical UML analog |
|----------|--------------|--------------------|
| Context | system + external actors diagram | Use-case / system context |
| Container | SPA, Gin, hub, SFU, auth, SQLite | Deployment / package |
| Component | conn, hub, room, registry, SFU, metrics | Component diagram |
| Code | key functions above | Class / sequence |

See [06. Workflows](06-workflows.md) for sequence-style flows of join, message,
and audio negotiation.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
