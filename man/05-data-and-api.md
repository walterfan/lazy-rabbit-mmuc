# 05. Data and API

<!-- maintained-by: human+ai -->

## Domain objects (`internal/domain`)

The domain is pure Go (no web/WebRTC imports) and holds all chat state
**in-memory** (no chat persistence). Source: `internal/domain/domain.go`,
`room.go`, `registry.go`.

### UML class diagram

```mermaid
classDiagram
    class RoomRegistry {
        <<interface>>
        +GetOrCreate(number, password) (Room, bool)
        +Get(number) Room
        +Remove(number)
        +Count() int
        +OccupantCount() int
    }
    class MemRegistry {
        -mu sync.Mutex
        -rooms map~string~Room
        -now func() time.Time
    }
    class Room {
        +Number string
        -password string
        -hasPass bool
        -occupants map~string~Occupant
        -seq int64
        -history []Message
        -historyCap int
        +Join(name, password) (Occupant, error)
        +Leave(name)
        +MarkOffline(name) bool
        +NewMessage(sender, body) (Message, error)
        +Occupants() []Occupant
        +History() []Message
        +IsOwner(name) bool
        +HasOccupant(name) bool
        +HasPassword() bool
        +Empty() bool
    }
    class Occupant {
        +Name string
        +Role Role
        +Presence Presence
    }
    class Message {
        +Seq int64
        +Room string
        +Sender string
        +Body string
        +TS time.Time
    }
    class Role {
        <<enumeration>>
        owner
        participant
    }
    class Presence {
        <<enumeration>>
        online
        offline
    }
    RoomRegistry <|.. MemRegistry : implements
    MemRegistry "1" o-- "*" Room : owns
    Room "1" o-- "*" Occupant : occupants (keyed by name)
    Room "1" *-- "*" Message : bounded history
    Occupant --> Role : has
    Occupant --> Presence : has
```

### Object reference

**Room** (`room.go`) — a MUC-style room keyed by number. Not concurrency-safe on
its own; the transport hub serializes access via a single goroutine.

| Field | Type | Notes |
|-------|------|-------|
| `Number` | `string` | 6–9 digit room id (exported) |
| `password` / `hasPass` | `string` / `bool` | Optional room password |
| `occupants` | `map[string]Occupant` | Keyed by name |
| `seq` | `int64` | Monotonic message sequence |
| `history` / `historyCap` | `[]Message` / `int` | Bounded, oldest-first (default cap 100) |

Key methods: `Join`, `Leave`, `MarkOffline`, `NewMessage`, `Occupants`,
`History`, `IsOwner`, `HasOccupant`, `HasPassword`, `Empty`.

**Occupant** (`domain.go`): `Name`, `Role` (`RoleOwner` | `RoleParticipant`),
`Presence` (`PresenceOnline` | `PresenceOffline`).

**Message** (`domain.go`): `Seq`, `Room`, `Sender`, `Body`, `TS`.

**RoomRegistry** (`registry.go`): interface (`GetOrCreate`, `Get`, `Remove`,
`Count`, `OccupantCount`); `MemRegistry` is the in-memory implementation and the
seam for a future shared/persistent store.

**Supporting value types** (`domain.go`): `Limits` (name/body/room-number length
bounds), `Settings` (guests, password enforcement, `PasswordRule`), and the
`PasswordRule` enum (`digits` | `alphanumeric`).

> The wire types `OccupantView` and `MessageView` (in `internal/transport`) are
> projections of `Occupant` and `Message` for JSON — see
> [Envelope fields](#envelope-fields-selected) below.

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
