## 1. Domain: message history

- [x] 1.1 Add a bounded history buffer field to `domain.Room` (default cap 100) in `internal/domain/room.go`
- [x] 1.2 Append each new message to the buffer in/after `NewMessage`, evicting the oldest when at cap
- [x] 1.3 Add a `History()` accessor returning messages in ascending sequence order (snapshot copy)
- [x] 1.4 Unit tests: append, bounded eviction, sequence ordering, empty history

## 2. Domain: occupant presence

- [x] 2.1 Add a `Presence` state (`online`/`offline`) to `domain.Occupant` in `internal/domain/domain.go`
- [x] 2.2 New occupants default to `online` in `Room.Join`
- [x] 2.3 Add `MarkOffline(name)` / reconnect handling so a join matching an existing offline occupant flips to `online` instead of failing uniqueness
- [x] 2.4 Keep explicit `Leave` as a hard delete; ensure offline occupants remain in the roster
- [x] 2.5 Unit tests: join online, disconnect→offline, reconnect→online, explicit leave removes, name-collision with online still fails

## 3. Transport: protocol additions

- [x] 3.1 Add `TypeHistory` and history payload fields to `Envelope` in `internal/transport/envelope.go`
- [x] 3.2 Add `presence` field to `OccupantView`; add `ts` and `reason` (`joined`/`left`/`disconnected`/`kicked`) to presence events
- [x] 3.3 Keep additions backward-compatible (older clients ignore new fields); reserved/unknown types still return an `error` envelope

## 4. Transport: hub behavior

- [x] 4.1 On join, include the room history snapshot and presence-aware occupant views in the hub join reply (`internal/transport/hub.go`)
- [x] 4.2 Emit enriched presence (`joined`, with role + online) to existing occupants only
- [x] 4.3 On explicit leave, remove occupant and broadcast presence `left` with timestamp
- [x] 4.4 On connection drop (no explicit leave), mark occupant offline, keep in roster, broadcast presence `disconnected`
- [x] 4.5 On kick, broadcast presence `kicked` with timestamp
- [x] 4.6 Base room teardown (`onEmpty`) on live connections so a room with only offline occupants is torn down and its history discarded
- [x] 4.7 Concurrency tests under `-race`: history replay + presence transitions do not violate single-goroutine ownership or single-writer rule

## 5. Transport: connection bootstrap

- [x] 5.1 On successful join, emit `TypeHistory` to the joiner before `TypeRoster` in `internal/transport/conn.go`
- [x] 5.2 Distinguish explicit leave vs. read-loop end (disconnect) and route the correct hub command
- [x] 5.3 Tests: late joiner receives history in order then roster; joiner does not receive its own `joined` event

## 6. Frontend: protocol and state

- [x] 6.1 Extend `frontend/src/protocol.ts` with history envelope, `presence` on occupant, and `ts`/`reason` on presence events
- [x] 6.2 In `frontend/src/composables/useChat.ts`, seed `messages` from the history envelope on join
- [x] 6.3 On presence `offline`/`disconnected`, update occupant status instead of removing; on `left`/`kicked`, remove; on `joined`, add/update with real role and online
- [x] 6.4 Append distinct system-notice items to `messages` for join/leave events

## 7. Frontend: UI

- [x] 7.1 Render an online/offline indicator per occupant in `frontend/src/components/ChatScreen.vue`, keeping offline occupants listed
- [x] 7.2 Style system notices distinctly from normal chat messages
- [x] 7.3 Ensure history renders in order on join with existing message rendering

## 8. Metrics

- [x] 8.1 Add a retained-history-size gauge and a presence-transition counter in `internal/metrics/metrics.go`
- [x] 8.2 Wire the new collectors from the hub on message append and presence transitions

## 9. Verification

- [x] 9.1 Run `make verify` (build, `-race` tests, lint/depguard) and fix issues
- [x] 9.2 Run `cd frontend && npm run verify`
- [x] 9.3 Run `make verify-all` (backend + frontend + E2E) and confirm late-join history, presence indicator, and join/leave notices work end to end
