# 06. Workflows

<!-- maintained-by: human+ai -->

The universal runtime pattern (`internal/transport/conn.go` `serveConn`):

> **read loop validates, sends a `hubCmd`, the hub mutates `domain.Room` and
> broadcasts, and the single writer goroutine emits to the socket.**

Connection goroutines never touch room state or the socket directly.

> Diagram note: Mermaid sequence messages must be a single arrow + label. Avoid
> `;` or a second clause in the label (it is parsed as a new statement). Keep one
> action per line.

## Startup (process boot)

How the single binary comes up (`cmd/server/main.go` `main`).

```mermaid
sequenceDiagram
    participant OS as OS / start.sh
    participant M as main()
    participant G as Gin engine
    participant A as auth (SQLite + JWT)
    participant S as transport.Server
    OS->>M: run binary (ADDR, env vars)
    M->>G: gin.New + Recovery
    M->>M: metrics.New and NewMemRegistry
    M->>M: DefaultConfig then loadSettings and loadICE
    M->>A: OpenSQLiteStore(USER_DB_PATH)
    A-->>M: store ready
    M->>A: NewTokenService(JWT_SECRET) and NewService
    M->>S: NewServer(cfg, registry, metrics, auth)
    Note over S: builds shared webrtc.API when ICE is enabled
    M->>G: srv.Routes (ws, api, metrics, healthz)
    M->>G: srv.ServeStatic(STATIC_DIR) if present
    alt TLS_CERT and TLS_KEY set
        M->>G: RunTLS(addr) HTTPS/WSS
    else
        M->>G: Run(addr) HTTP
    end
```

Boot facts:

- **Listen address** from `ADDR` (default `:8750`).
- **Config**: `DefaultConfig()` then env overlays — `loadSettings()` (guests,
  password policy) and `loadICE()` (STUN/TURN, `UDP_MUX_PORT`).
- **Auth store** opens SQLite at `USER_DB_PATH` (default `./data/users.db`). If
  `JWT_SECRET` is unset and guests are allowed, an ephemeral per-process secret
  is used; if guests are disabled, an unset secret is fatal.
- **SFU**: `NewServer` builds one shared `webrtc.API` (Opus MediaEngine + UDP
  mux) when ICE is configured; per-room SFUs are created lazily on first join.
- **Static frontend** is served from `STATIC_DIR` (default `frontend/dist`) when
  it exists — the single-artifact model.
- **TLS is cert-gated**: both `TLS_CERT` and `TLS_KEY` enable HTTPS/WSS; otherwise
  plaintext HTTP.

## Connection lifecycle (per WebSocket)

```mermaid
sequenceDiagram
    participant C as Client
    participant G as Gin /ws
    participant R as read loop (serveConn)
    participant W as writeLoop
    C->>G: GET /ws (Upgrade)
    G->>R: serveConn(conn)
    R->>W: start single writer goroutine
    loop until close
        C->>R: Envelope in
        R->>R: validate and route to hub
        W-->>C: Envelope out (from send chan)
    end
    Note over R,W: on close, leave/disconnect then writer stops
```

## Join a room

```mermaid
sequenceDiagram
    participant C as Client
    participant R as read loop (serveConn)
    participant H as hub actor
    participant W as writeLoop
    C->>R: Envelope join (room, nick, password?, token?)
    R->>R: resolve identity and validate room/name/password
    R->>H: hubCmd join
    H->>H: domain.Room.Join returns Occupant(online)
    H-->>W: history (to joiner)
    H-->>W: roster (to joiner)
    H-->>W: presence joined (to others)
    W-->>C: history then roster
```

- First joiner becomes `owner`; others `participant`.
- Duplicate online name returns `error{name_taken}` (connection stays open).
- A name matching an existing **offline** occupant is treated as a **reconnect**
  (flips back online), not a collision.
- Late joiners receive the bounded message **history** before the roster.

## Send a message

```mermaid
sequenceDiagram
    participant C as Sender
    participant H as hub actor
    participant O as All occupants
    C->>H: hubCmd message (body)
    H->>H: Room.NewMessage assigns seq and appends history
    H-->>O: Envelope message (nick, body, seq, ts)
```

Server assigns the sequence number, so every client observes the same ordering.
Messages are appended to the room's bounded history for later joiners.

## Leave, disconnect, kick

- **Leave** (explicit): occupant removed; `presence{left}` broadcast; audio torn
  down.
- **Disconnect** (socket dropped): occupant marked **offline** but kept in the
  roster; `presence{disconnected}`; audio torn down. Reconnect flips online.
- **Kick** (host only): target receives `kicked`, is removed, `presence{kicked}`
  broadcast, socket force-closed; audio torn down.
- The room is auto-removed when the last **live connection** leaves, releasing
  history and all SFU peer connections.

## Audio session (WebRTC / Pion SFU)

```mermaid
sequenceDiagram
    participant C as Browser (RTCPeerConnection)
    participant H as hub actor
    participant S as RoomSFU (Pion)
    participant O as Other occupants
    C->>H: webrtc-offer (SDP after getUserMedia and addTrack)
    H->>S: HandleOffer
    S-->>H: answer SDP plus async server ICE
    H-->>C: webrtc-answer then webrtc-ice
    C-->>H: webrtc-ice (trickle)
    H->>S: AddICECandidate
    Note over S: OnTrack fans out RTP to other peers
    S-->>H: request renegotiation for existing peers
    H-->>O: webrtc-offer (server-initiated)
    O-->>H: webrtc-answer
    H-->>O: presence audio-on for C
```

- Any occupant may **Join Audio**; the browser captures the mic, opens one
  `RTCPeerConnection`, and sends `webrtc-offer`.
- The SFU forwards each publisher's Opus track to the **other** occupants (never
  self-echo, never cross-room). Media flows over SRTP/UDP, not the WebSocket.
- When a new publisher joins, the server **renegotiates** existing peers so they
  receive the new track.
- **Mute** toggles the local track's `enabled` client-side — no renegotiation.
- Signaling before joining a room returns `error{not_joined}`.

## Auth (optional)

```mermaid
sequenceDiagram
    participant C as Client
    participant A as Gin /api
    C->>A: POST /api/signup (username, password)
    C->>A: POST /api/login returns token (JWT)
    C->>A: Envelope join (token)
    Note over A: token verified and occupant name taken from token
```

When `ALLOW_GUESTS=false`, a valid JWT is required and the occupant name comes
from the token.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
