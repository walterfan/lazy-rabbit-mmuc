## Context

The chat is a Go + Gin backend with a per-room actor hub and a Vue 3 frontend, communicating over a single WebSocket `Envelope` JSON protocol. Room state is owned by a single hub goroutine; connection goroutines talk to it only through the `cmds` channel, and all socket writes go through one writer goroutine per connection (gorilla/websocket forbids concurrent writes).

Current gaps (grounded in the code):
- `domain.Room` has a monotonic `seq` but no message buffer — messages are dropped after `broadcastAll` (`hub.go handleMessage`).
- `domain.Occupant` has only `Name` and `Role`; leaving hard-deletes the occupant. There is no online/offline state.
- A `presence` envelope already exists with actions `joined`/`left` (`envelope.go`), broadcast on join/leave/kick, but it carries no timestamp/reason and the frontend shows no in-chat notice.
- On join, the newcomer receives a `TypeRoster` envelope with the full occupant list but no history.

This change adds three capabilities: `message-history`, `occupant-presence`, and `join-leave-notifications`. It is a cross-cutting change (domain + transport + protocol + frontend) with a data-model change and protocol additions, so a design doc is warranted.

## Goals / Non-Goals

**Goals:**
- Retain a bounded, in-memory, per-room message history and replay it to a newcomer on join.
- Add `online`/`offline` presence to occupants; keep offline occupants in the roster; render an indicator.
- Enrich presence events with timestamp and reason (`joined`/`left`/`disconnected`/`kicked`) and surface them as in-chat system notices.
- Keep the single `Envelope` shape; make all additions backward-compatible (older clients ignore new fields).
- Preserve the actor model: history and presence remain owned by the hub goroutine; no new locks in the hot path.

**Non-Goals:**
- Persistent storage of history (stays in memory; `RoomRegistry` interface remains the seam for a future persistent implementation).
- Pagination / infinite scroll of history beyond the bounded buffer.
- Rich presence states beyond online/offline (no away/typing/last-seen timeline).
- WebRTC / audio (still reserved Phase-2).
- Cross-room or cross-restart history durability.

## Decisions

### D1: History storage — bounded ring buffer on `domain.Room`
Store history as a slice on `Room` with a configurable cap (default 100), evicting the oldest when full. `NewMessage` already assigns seq/timestamp; append into the buffer there (or in the hub immediately after) so retention and broadcast stay in sync and within the hub goroutine.
- **Why:** Keeps ordering trivially correct (append order == seq order), no extra synchronization since only the hub goroutine mutates `Room`.
- **Alternatives:** container/ring (more code, marginal benefit at N=100); external store (out of scope, violates in-memory non-goal). Rejected.

### D2: History delivery — new `history` envelope, sent only to the joiner
Add `TypeHistory` carrying a `[]Message`-shaped payload (reuse the message wire fields). The hub returns the history snapshot in its join reply alongside occupants; `conn.go` emits `TypeHistory` to the joiner before `TypeRoster`.
- **Why:** Separates "here is the past" from "here is who's here now"; keeps `TypeRoster` unchanged; delivered only to the joiner so existing occupants are unaffected.
- **Alternatives:** Extend roster with a messages field (overloads roster semantics); replay as individual `message` envelopes (would look like new live messages, breaks ordering/notification semantics). Rejected.

### D3: Presence model — status field on `Occupant` + `OccupantView`; disconnect ≠ leave
Add a `Presence` (`online`/`offline`) field to `domain.Occupant` and to the wire `OccupantView`. Distinguish two paths in the hub:
- **Explicit leave** (`TypeLeave` command): remove occupant from the roster (current behavior).
- **Connection drop** (read loop ends without a leave): mark occupant `offline` but keep them in the room; broadcast a presence update.
Rejoin with the same name flips the existing offline occupant back to `online` rather than failing the name-uniqueness check.
- **Why:** Matches the spec — offline occupants stay visible; reconnect is graceful. Uniqueness check must special-case an existing offline occupant of the same name.
- **Alternatives:** Always mark offline (never remove) — clutters roster with ghosts and complicates room emptiness/removal. Always remove (current) — loses presence. Rejected in favor of the split.

### D4: Room emptiness now counts online occupants
`removeHub`/`onEmpty` currently triggers when `len(clients) == 0`. With offline occupants retained, base hub teardown on connected clients (which already tracks live connections), so a room with only offline occupants is still torn down once no sockets remain — and its history is discarded (per `message-history` spec).
- **Why:** Avoids leaking rooms/history that no live client can ever see; keeps the in-memory, room-lifetime scope for history.
- **Trade-off:** An offline occupant's "slot" does not survive the last disconnect; reconnecting after everyone left is a fresh room. Acceptable for in-memory scope.

### D5: Enriched presence envelope — additive fields
Extend `presence` events with `ts` (timestamp) and a `reason` value (`joined`/`left`/`disconnected`/`kicked`), reusing existing `Action` where possible and adding `reason`/`ts`. Include the occupant's role/presence so the frontend can update the indicator without guessing (fixes the current hardcoded `'participant'` role in `useChat.ts`).
- **Why:** Backward-compatible; older clients ignore new fields; frontend can render accurate notices and indicators.

### D6: Frontend — keep offline occupants, render indicator + system notices
`useChat.ts`: on presence `offline`, update the occupant's status instead of removing; on `left`/`kicked`, remove; on `joined`, add/update with real role + online. Append a system-notice item (distinct type) to `messages` for join/leave events. `ChatScreen.vue`: render an online/offline dot per occupant and style system notices differently from chat lines. On join, seed `messages` from the `history` envelope.
- **Why:** Directly satisfies the presence and notification specs with minimal UI surface.

### D7: Metrics — add history size and presence transition collectors
Add a gauge for retained history size (or a summary) and a counter for presence transitions (online↔offline) in `internal/metrics`, wired from the hub.
- **Why:** Observability for the new features, consistent with existing Prometheus collectors.

## Risks / Trade-offs

- **[Memory growth from many rooms × history buffer]** → Cap per-room history (default 100) and discard on room removal; buffer is bounded and small.
- **[Name-uniqueness vs. reconnect collision]** → Special-case: a join whose name matches an existing *offline* occupant is treated as reconnect (flip to online), not a duplicate error. A join matching an *online* occupant still fails as today.
- **[Slow-client backpressure on history replay]** → History goes through the same non-blocking `deliver`; a very large first payload could pressure the send buffer. Mitigate by keeping the cap modest and sending history as one envelope the writer drains normally.
- **[Protocol drift between Go and TS]** → Keep field names identical across `envelope.go` and `protocol.ts`; add tests for round-trip of new fields.
- **[System notices inflating message list]** → Notices are a distinct item type, not persisted to history buffer; they are client-side only and can be styled/filtered.
- **[Ordering of history vs. live messages during join]** → Send `history` before `roster`, and only start delivering live broadcasts to the joiner after the hub has registered them; the actor model already serializes this within the hub goroutine.

## Migration Plan

- Purely additive protocol; no data migration (in-memory). Deploy backend and frontend together for full UX, but a new backend with an old frontend still works (new fields ignored) and an old backend with a new frontend degrades gracefully (no history/presence fields → empty history, occupants treated as online).
- **Rollback:** revert the commit; no persisted state to unwind.

## Open Questions

- Should the history cap be configurable via existing config (`openspec/config.yaml` / server flags) or a constant? Default to a constant (100) unless a config knob is requested.
- Should `disconnected` occupants auto-expire after a timeout even while a room stays alive, or only clear on explicit leave / room removal? Default: clear only on leave/room removal (simplest, matches specs).
