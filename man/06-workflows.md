# 06. Workflows

<!-- maintained-by: human+ai -->

The universal runtime pattern (`internal/transport/conn.go` `serveConn`):

> **read loop validates → sends a `hubCmd` → hub mutates `domain.Room` and
> broadcasts → single writer goroutine emits to the socket.**

Connection goroutines never touch room state or the socket directly.

## Join a room

```mermaid
sequenceDiagram
    participant C as Client
    participant R as read loop (serveConn)
    participant H as hub actor
    participant W as writeLoop
    C->>R: Envelope{join, room, nick, password?, token?}
    R->>R: resolve identity, validate room#, name, password
    R->>H: hubCmd{join}
    H->>H: domain.Room.Join → Occupant(online)
    H-->>W: history (to joiner)
    H-->>W: roster (to joiner)
    H-->>W: presence{joined} (to others)
    W-->>C: history, then roster
```

- First joiner becomes `owner`; others `participant`.
- Duplicate online name → `error{name_taken}` (connection stays open).
- A name matching an existing **offline** occupant is treated as a **reconnect**
  (flips back online), not a collision.
- Late joiners receive the bounded message **history** before the roster.

## Send a message

```mermaid
sequenceDiagram
    participant C as Sender
    participant H as hub actor
    participant O as All occupants
    C->>H: hubCmd{message, body}
    H->>H: Room.NewMessage → seq++, append history
    H-->>O: Envelope{message, nick, body, seq, ts}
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
    C->>H: webrtc-offer (SDP, after getUserMedia + addTrack)
    H->>S: HandleOffer
    S-->>H: answer SDP + (async) server ICE
    H-->>C: webrtc-answer, webrtc-ice…
    C-->>H: webrtc-ice (trickle)
    H->>S: AddICECandidate
    Note over S: OnTrack → fan-out RTP to other peers
    S-->>H: renegotiate existing peers (new publisher)
    H-->>O: webrtc-offer (server-initiated); O answers
    H-->>O: presence{audio-on} for C
```

- Any occupant may **Join Audio**; the browser captures the mic, opens one
  `RTCPeerConnection`, and sends `webrtc-offer`.
- The SFU forwards each publisher's Opus track to the **other** occupants (never
  self-echo, never cross-room). Media flows over SRTP/UDP, not the WebSocket.
- When a new publisher joins, the server **renegotiates** existing peers so they
  receive the new track.
- **Mute** toggles the local track's `enabled` client-side — no renegotiation.
- Signaling before joining a room → `error{not_joined}`.

## Auth (optional)

```mermaid
sequenceDiagram
    participant C as Client
    participant A as Gin /api
    C->>A: POST /api/signup {username, password}
    C->>A: POST /api/login → { token (JWT) }
    C->>A: Envelope{join, token}
    Note over A: token verified; occupant name from token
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
