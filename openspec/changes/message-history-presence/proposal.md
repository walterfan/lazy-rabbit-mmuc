## Why

Today the chat drops every message right after broadcasting it, so a user who joins a room late sees an empty pane and misses all prior conversation. Occupants also have no online/offline state — leaving simply deletes them from the roster — and there is no visible in-chat notice when someone joins or leaves. This makes late joins confusing and hides who is actually present.

## What Changes

- Retain a bounded, in-memory message history per room (newest N messages) and replay it to a newcomer when they join, so they immediately see recent conversation.
- Track per-occupant presence state (`online` / `offline`) in the domain and on the wire; keep an occupant in the roster while offline instead of removing them, and render an online/offline indicator in the UI.
- Enrich join/leave notifications: presence events carry a timestamp and reason (`joined` / `left`), and the frontend surfaces them as lightweight in-chat system notices in addition to updating the roster indicator.
- Extend the wire protocol: add a history-replay envelope (or extend the roster) and add a presence/status field to the occupant view; keep the single `Envelope` shape and reject unknown types with an `error` envelope as today.
- Add metrics for history buffer size and presence transitions.

No breaking changes to the existing `join` / `message` / `leave` client-to-server flow; new fields are additive and older clients ignore them.

## Capabilities

### New Capabilities
- `message-history`: Per-room retention of recent messages and replay of that history to occupants when they join a room.
- `occupant-presence`: Tracking and broadcasting each occupant's online/offline presence state, keeping offline occupants visible in the roster with a status indicator.
- `join-leave-notifications`: Timestamped join/leave presence events surfaced to occupants as in-chat notices, distinguishing voluntary leave, disconnect, and kick.

### Modified Capabilities
<!-- No existing specs in openspec/specs/; all capabilities are new. -->

## Impact

- **Domain** (`internal/domain/`): add a bounded history buffer and message append to `Room` (`room.go`); add presence state to `Occupant` (`domain.go`); leave becomes a presence transition rather than always a hard delete.
- **Transport** (`internal/transport/`): extend `Envelope` / `OccupantView` with presence + history fields (`envelope.go`); replay history on join and enrich presence broadcasts in the hub (`hub.go`); bootstrap newcomers with history + roster in `conn.go`.
- **Frontend** (`frontend/src/`): extend `protocol.ts` types; render history on join, keep offline occupants with an indicator, and show join/leave notices (`useChat.ts`, `ChatScreen.vue`).
- **Metrics** (`internal/metrics/`): new collectors for history size and presence transitions.
- **Dependencies**: none new; history is in-memory (registry interface remains the seam for future persistence).
