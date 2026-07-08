# 05. Data and API

<!-- maintained-by: human+ai -->

## Domain data models (`internal/domain`)

In-memory only (no chat persistence). Source: `internal/domain/domain.go`,
`room.go`.

- **Room** (`room.go`): `Number`, password (+`hasPass`), `occupants` map,
  monotonic `seq`, bounded `history` (default cap 100), clock.
- **Occupant** (`domain.go`): `Name`, `Role` (`owner` | `participant`),
  `Presence` (`online` | `offline`).
- **Message** (`domain.go`): `Seq`, `Room`, `Sender`, `Body`, `TS`.
- **RoomRegistry** (`registry.go`): interface; `MemRegistry` is the in-memory
  implementation and the seam for a future shared/persistent store.

## Persistence: user store (`internal/auth`)

The only persisted data. SQLite via `modernc.org/sqlite`, path from
`USER_DB_PATH` (default `./data/users.db`). Stores accounts (username + hashed
password); login issues a JWT (HS256, `JWT_SECRET`). Chat/room state is never
persisted.

## HTTP API (`internal/transport/server.go` `Routes`)

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/healthz` | Liveness — returns `ok` |
| GET | `/metrics` | Prometheus metrics |
| GET | `/api/settings` | Read-only policy + audio ICE config for the browser |
| POST | `/api/signup` | Create an account (only when auth enabled) |
| POST | `/api/login` | Authenticate → `{ token }` (JWT) |
| GET | `/ws` | WebSocket upgrade — the chat + audio-signaling channel |
| GET | `/*` | Static SPA (fallback serves `index.html`, incl. `/rooms/<n>`) |

`/api/settings` returns policy (`allowGuests`, `enforceRoomPassword`,
`passwordRule`, room/password length bounds), `audioEnabled`, and `iceServers`
(STUN/TURN for the browser `RTCPeerConnection`).

## WebSocket protocol — the single `Envelope`

All real-time traffic is one JSON `Envelope` type over `/ws`
(`internal/transport/envelope.go`, mirrored in `frontend/src/protocol.ts`).
Fields are optional per message type (`omitempty`). Unknown types return an
`error` envelope **without** dropping the connection.

### Envelope types

| Type | Direction | Purpose |
|------|-----------|---------|
| `join` | client → server | Join a room (`room`, `nick`, optional `password`, `token`) |
| `roster` | server → client | Full occupant list on join |
| `history` | server → client | Retained recent messages replayed to a joiner |
| `message` | both | Chat text (server assigns `seq`, `ts`) |
| `presence` | server → client | Join/leave/disconnect/kick + audio-on/off; carries `action`, `reason`, `presence`, `role` |
| `leave` | client → server | Explicit leave |
| `kick` | client(host) → server | Remove an occupant (`nick` = target) |
| `kicked` | server → target | You were removed |
| `error` | server → client | `code` + `error` message; connection stays open |
| `webrtc-offer` | both | SDP offer (client publish, or server renegotiation) |
| `webrtc-answer` | both | SDP answer |
| `webrtc-ice` | both | Trickle ICE candidate (`candidate`, `sdpMid`, `sdpMLineIndex`) |

### Envelope fields (selected)

`type`, `room`, `nick`, `password`, `token`, `body`, `seq`, `ts`, `action`,
`reason`, `presence`, `role`, `occupants[]`, `messages[]`, `error`, `code`,
`sdp`, `candidate`, `sdpMid`, `sdpMLineIndex`, `target`.

- **Audio media never travels in the envelope** — only SDP/ICE metadata does.
  Opus audio flows over WebRTC/SRTP (UDP) to the SFU.
- `OccupantView`: `name`, `role`, `presence`, `publishing`.
- `MessageView` (history): `seq`, `nick`, `body`, `ts`.

## Error codes

Returned in `error` envelopes: `not_joined`, `name_taken`, `unauthorized`,
`not_occupant`, `forbidden`, `validation`, `already_joined`, `webrtc_failed`,
`not_implemented`, `unknown_type`.

See [06. Workflows](06-workflows.md) for how these messages sequence during join,
messaging, and audio negotiation.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
