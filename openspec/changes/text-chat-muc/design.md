## Context

This is a greenfield project: a simple multi-media multi-user chat (MMUC) service inspired by XMPP MUC (Multi-User Chat, XEP-0045) semantics, but simplified and modernized. Phase 1 delivers real-time group **text** chat; Phase 2 adds **audio** talk via WebRTC on the same room model.

Stack: Go + Gin (HTTP/WebSocket) and Pion (WebRTC, Phase 2) on the backend; Vue 3 + Vite + Tailwind CSS on the frontend. The methodology combines SDD (spec-driven, via OpenSpec), DDD (a clear chat domain), TDD (tests written against spec scenarios), and MDD (metrics defined up front and used as acceptance signals).

Current state: empty repository with OpenSpec scaffolding only.

## Goals / Non-Goals

**Goals:**
- Real-time group text chat: join a room by nickname, see occupants, send/receive messages instantly.
- MUC-style room model: auto-created rooms, occupant list, presence, owner/participant roles, empty-room cleanup.
- A single WebSocket protocol with an extensible JSON envelope, so Phase 2 WebRTC signaling reuses the same channel.
- Metrics from day one (active rooms, occupants, messages, connections) exposed for Prometheus and used as acceptance signals (MDD).
- A clean DDD-style backend: domain (Room, Occupant, Message) separated from transport (WebSocket) and infrastructure (metrics).
- Testable by construction: each spec scenario maps to a unit or integration test (TDD).

**Non-Goals (this change):**
- WebRTC audio/video transport (Phase 2). The protocol is designed to accommodate it, but no Pion peer connections are implemented now.
- Persistent message history / database. Phase 1 is in-memory only.
- Authentication / accounts / federation. Nicknames are unauthenticated per room.
- Horizontal scaling / multi-node room distribution (single-process only for now).

## Decisions

### D1: In-memory room registry keyed by room number, single process
Rooms and occupants live in an in-memory registry keyed by room number, guarded by a mutex (or per-room goroutine + channels). A room number is a user-supplied string (typically numeric, e.g. `1234`); the first join for an unknown room number creates it. Rationale: simplicity, no external DB, fits a "simple" chat goal, and makes create/join a single user action. Alternative considered: Redis-backed rooms for multi-node — rejected as premature; the domain interface (`RoomRegistry`) is defined so a persistent implementation can be swapped in later.

### D2: Client-server protocol map (WebSocket + HTTP; WebRTC for audio only)
The client-server protocol is layered by concern rather than a single transport:

| Concern | Protocol | Phase |
| --- | --- | --- |
| Static asset / page load and Prometheus `/metrics` | HTTP | 1 |
| Presence, roster, control, and all text messages | **WebSocket** (single connection, JSON envelope) | 1 |
| WebRTC signaling (offer / answer / ICE candidate) | **WebSocket** (same connection, reused) | 2 |
| Audio media | **WebRTC / SRTP** to a Pion **SFU** on the server | 2 |
| Text over WebRTC DataChannel | **Not used** — text stays on WebSocket permanently | — |

Decisions and rationale:
- **One WebSocket per client** carries the JSON envelope for presence, roster, control, and text. One connection keeps the model simple and gives Phase 2 a ready-made signaling channel.
- **Text always stays on the WebSocket** (server-relayed), never on a WebRTC DataChannel. Rationale: the server must assign sequence numbers, enforce ordering, broadcast presence, and emit metrics (per the `text-messaging` and `chat-observability` specs); a peer-to-peer DataChannel would bypass those guarantees and complicate group chat. DataChannel is reserved for possible future non-text use only.
- **Phase 2 audio uses a Pion SFU topology**: each client publishes one audio stream to the Go/Pion server, which forwards (selectively forwards) it to the other occupants. Rationale: scales to many occupants (avoids mesh O(n^2) connections), lets the server observe/meter media, and maps cleanly onto the existing room-hub model. Alternative considered: full mesh (signaling-only server) — rejected for group rooms because connection count and client upload grow with occupant count; simpler only for 2 peers.

Alternative for text transport considered: separate REST for messages + WS for presence — rejected because it complicates ordering and duplicates connection state.

### D3: Server-assigned sequence numbers for ordering
The server stamps each broadcast message with a monotonic per-room sequence number and a server timestamp. Rationale: guarantees all occupants observe identical ordering without relying on client clocks. Alternative: client timestamps — rejected due to clock skew.

### D4: Actor-per-room concurrency model
Each room runs a single goroutine ("hub") owning its occupant map and inbound command channel; connection goroutines send commands (join/leave/message) to the hub, which broadcasts out. Rationale: eliminates data races on room state without coarse global locks. Alternative: shared map + RWMutex — acceptable but more error-prone under broadcast fan-out.

### D5: DDD layering
- `domain`: `Room`, `Occupant`, `Message`, `Role`, and interfaces (`RoomRegistry`). Pure Go, no framework imports — unit-testable.
- `transport`: Gin routes, WebSocket upgrade, envelope encode/decode, connection lifecycle.
- `metrics`: Prometheus collectors, wired via the domain's event hooks.
Rationale: keeps business rules independent of Gin/WS so TDD can target the domain directly.

### D6: Envelope protocol shape
JSON envelope over the WebSocket: `{ "type": "...", "room": "...", "nick": "...", "password": "...", "body": "...", "seq": N, "ts": "...", "occupants": [...] }` (`password` present only on `join`). Phase-1 types: `join`, `leave`, `presence`, `message`, `roster`, `error`. Reserved Phase-2 SFU-signaling types carried on the same WebSocket: `webrtc-offer`, `webrtc-answer`, `webrtc-ice` (client<->SFU negotiation). Rationale: one shape, forward-compatible, matches spec `realtime-signaling`. Note: audio media does NOT flow through this envelope — it flows over the WebRTC/SRTP peer connection to the Pion SFU; only signaling metadata uses the envelope.

### D7: Frontend architecture and UI flow
Vue 3 `<script setup>` with a composable `useChat()` wrapping the WebSocket, Pinia-free reactive state (refs for occupants + messages). Vite for dev/build, Tailwind for styling. The UI has two screens: (1) an **entry screen** with a room-number input and a nickname input plus a single "Join" button (create and join are the same action — no separate create step), and (2) a **chat screen** showing the occupant list, a scrolling message list, and a message composer. On Join, the composable opens the WebSocket and sends a `join` envelope with the room number and nickname; the app switches to the chat screen on the `roster` reply and shows an inline error on an `error` reply. Rationale: minimal moving parts for a simple app; composable isolates protocol so Phase 2 audio UI plugs in cleanly.

### D8: Metrics-driven acceptance signals (MDD)
Define targets before coding, e.g.: message broadcast p95 latency < 50ms locally; sustain 200 msgs/sec across a 10-occupant room; occupant/room gauges accurate within one scrape interval. These become the Phase-1 acceptance checks alongside spec tests.

### D9: Test harness — "tighten the free half, add the missing half"
Following the AI-harness approach (ref: fanyamin.com/blog/golang-ai-harness), the project ships a single verification gate that any change must pass green before merge. Backend and frontend each expose a `make verify` (or npm script) so local and CI run the exact same commands.

**Backend (Go) harness:**
- *Free half, tightened into the gate:* `gofmt -l` (format), `go vet ./...` (static), `go build ./...` (kills hallucinated APIs/deps), `go mod tidy` + `git diff --exit-code go.mod go.sum` (no sneaked deps), `go test -race -coverprofile` (race detector + coverage floor, e.g. COVER_MIN=70).
- *Missing half, added:* `AGENTS.md` (context map, error/context/concurrency rules, sample handler); `internal/` package layout by domain; `depguard` in `golangci-lint` to forbid cross-domain/cross-layer imports (e.g. `transport` must not reach into another domain's internals, `domain` must not import `net/http` or `gin`); `golangci-lint` meta-gate with `errcheck`, `errorlint`, `govet`, `staticcheck`, `gosec`, `bodyclose`, `noctx`, `contextcheck`, `depguard`; **table-driven tests** for domain rules (nickname uniqueness, password auth, sequence ordering, validation); **godog BDD** feature files for the highest-risk flows (join/password auth, presence on disconnect, duplicate-name rejection, message ordering) — these double as executable acceptance criteria for the milestones.
- *End-to-end (Go):* an `httptest`/`websocket` harness that spins up the real server in-process, connects two or more WebSocket clients, and drives full join → message → presence → leave flows asserting envelopes and metrics — one integration test per spec scenario group.

**Frontend (Vue) harness:**
- *Static gate:* `eslint` + `prettier --check` + `vue-tsc --noEmit` (type check), fails CI on any issue.
- *Unit/component:* **Vitest** + `@vue/test-utils` for the `useChat()` composable (mock WebSocket) and the entry/chat components (validation, disabled Join, error rendering, occupant-list updates) — table-style cases mirroring the `chat-ui` spec scenarios.
- *End-to-end:* **Playwright** driving a real browser against the running Go server. Two browser contexts join the same room number and exchange messages; tests assert roster, live presence, password-protected join (correct/wrong/missing), and duplicate-name rejection — the acceptance script for each milestone.

**One combined gate:** a top-level `make verify` (or `just verify`) runs backend verify, frontend verify, and the cross-stack Playwright E2E suite. CI runs the same target; a red on any check blocks merge. This is the harness that lets you accept each milestone by running commands, not by eyeballing.

### D10: Milestones as end-to-end acceptance checkpoints
Work is sliced into vertical, demoable milestones. Each milestone has (a) a user-visible outcome, (b) the spec scenarios it must satisfy, and (c) the exact harness commands that must pass to accept it. See the **Milestones** section below. A milestone is "done" only when its listed backend `make verify`, frontend checks, and the milestone's godog + Playwright acceptance scripts are green.

## Milestones

Each milestone is independently demoable and accepted by running the listed harness commands (no manual eyeballing required).

### M0 — Harness & skeleton (walking skeleton)
- **Outcome:** Repo builds and the empty gate runs green. `GET /healthz` returns 200; `/metrics` is scrapeable; the Vue app loads a blank entry screen.
- **Specs:** chat-observability (metrics endpoint, scrapeable).
- **Backend harness:** `make verify` (gofmt, vet, build, tidy-check, golangci-lint, `go test -race -cover`) passes on the skeleton.
- **Frontend harness:** `eslint`, `vue-tsc --noEmit`, `vitest run` pass on the skeleton.
- **E2E acceptance:** Playwright smoke — app loads, entry screen renders room-number/name/password inputs and a disabled Join button.

### M1 — Join a room by number with a name (presence)
- **Outcome:** A user types a room number + name and joins; a second user joins and both see the live occupant list; leaving/disconnect updates the roster.
- **Specs:** chat-room (room number, auto-create, name required + per-room unique, join/leave presence, roles, empty-room cleanup); realtime-signaling (WS endpoint, envelope, join handshake, malformed-frame); chat-ui (entry screen, transition to chat, live occupant list).
- **Backend harness:** table-driven tests for room-number validation, name uniqueness, role assignment, empty-room cleanup; godog feature `join.feature` (duplicate-name rejection, presence on disconnect); in-process WS integration test for two clients join → roster → leave.
- **Frontend harness:** Vitest for `useChat()` join flow and occupant-list updates on `presence`.
- **E2E acceptance:** Playwright — two browser contexts join room `1234`; assert each sees the other in the roster; close one context and assert the other's roster updates.

### M2 — Real-time text chat
- **Outcome:** Occupants exchange text messages in real time; all see the same order; sender/timestamp shown; invalid/oversized/non-occupant messages rejected.
- **Specs:** text-messaging (send/broadcast incl. sender, metadata, ordering, non-occupant rejection, body validation); chat-ui (message send/display).
- **Backend harness:** table-driven tests for sequence ordering, body validation (empty/oversized), non-occupant rejection; godog `message-ordering.feature`; in-process WS integration test asserting consistent seq ordering across clients.
- **Frontend harness:** Vitest for composer send + incoming `message` rendering.
- **E2E acceptance:** Playwright — context A sends `hello`, context B receives it with sender A; interleave A/B messages and assert identical ordering on both.

### M3 — Optional room password (host-set)
- **Outcome:** The first occupant may set a room password; later joiners must supply the correct password; wrong/missing password is rejected with an inline error and the client can retry.
- **Specs:** chat-room (optional room password set by host); realtime-signaling (join with password field, failed join keeps connection open); chat-ui (optional password input, error surfacing).
- **Backend harness:** table-driven tests for password set/verify (open room, correct, wrong, missing); godog `password-auth.feature`; integration test that a rejected join keeps the socket open for retry.
- **Frontend harness:** Vitest for optional password field (Join not blocked when empty) and error rendering on rejected join.
- **E2E acceptance:** Playwright — host creates room with password; a second context joins with correct password (admitted), wrong password (error + stays on entry), then retries correctly (admitted).

### M4 — Observability & MDD acceptance
- **Outcome:** Metrics reflect live state and meet the MDD targets under a scripted load run.
- **Specs:** chat-observability (room/occupant gauges, message/connection counters, metrics-driven acceptance signals).
- **Backend harness:** integration test asserting gauges/counters change with join/leave/message; a load script (10 occupants, 200 msgs/sec) that scrapes `/metrics` and checks the targets from D8; race detector on throughout.
- **Frontend harness:** n/a (metrics are backend).
- **E2E acceptance:** run the load script and assert the messages-per-second rate and gauge accuracy meet the D8 thresholds; `make verify` remains green.

### M5 — Phase-2 groundwork (no audio yet)
- **Outcome:** The protocol accepts reserved `webrtc-*` types gracefully (returns `error`, keeps serving text); Pion SFU plan documented.
- **Specs:** realtime-signaling (extensible for future WebRTC negotiation).
- **Backend harness:** table-driven test that unknown/reserved types return `error` without dropping the connection or breaking text/presence.
- **E2E acceptance:** Playwright — send a `webrtc-offer` from the client, assert an `error` envelope and that subsequent text still flows.

## Risks / Trade-offs

- **In-memory state lost on restart** → Acceptable for Phase 1 (ephemeral chat); document clearly and hide behind `RoomRegistry` interface for a future persistent impl.
- **Single-process scaling ceiling** → Acceptable now; the actor-per-room model and registry interface keep a future sharded/Redis design open.
- **WebSocket connection leaks on abrupt disconnect** → Mitigate with read deadlines / ping-pong keepalive and connection-timeout-driven occupant removal (covered by chat-room spec).
- **Nickname squatting / no auth** → Accepted non-goal; uniqueness is per-room only. Note as a Phase-3 concern.
- **Protocol churn when WebRTC lands** → Mitigate by making envelope `type` extensible and returning `error` (not disconnect) for unknown types (covered by realtime-signaling spec).
- **Broadcast fan-out backpressure** (slow client blocks room hub) → Mitigate with per-connection buffered send channels and drop-or-disconnect policy on overflow.

## Migration Plan

Greenfield — no migration. Deployment: single Go binary serving the WebSocket + metrics endpoints, with the built Vue static assets served either by Gin or a separate static host. Rollback = redeploy previous binary; no data migration since state is in-memory.

## Resolved Decisions

- **Client-server protocol** (D2): HTTP for assets + `/metrics`; WebSocket for all Phase-1 realtime (presence, roster, control, text); Phase-2 audio over WebRTC/SRTP to a Pion **SFU** with signaling reused on the same WebSocket. Text stays on WebSocket permanently — no DataChannel.

## Open Questions

- ~~Should the built frontend be embedded in the Go binary (via `embed`) or served separately?~~ **Resolved:** the backend serves the built frontend from a static directory (`frontend/dist`, override with `STATIC_DIR`) with SPA fallback; `start.sh` builds both and runs one process. Single-artifact deployment; dev still uses the Vite dev server with a `/ws` + `/metrics` proxy.
- Max message body length and per-room occupant cap — pick concrete defaults during implementation (e.g., 4KB body, 100 occupants).
- Keepalive interval and connection-timeout window values for occupant removal.
- Password handling: store the room password hashed vs. plaintext in memory. **TLS resolved:** the server is cert-gated — set `TLS_CERT`+`TLS_KEY` (or `./start.sh --tls`) to serve HTTPS/WSS; leave them empty for plaintext HTTP in local dev. `generate-certs.sh` produces a self-signed cert with localhost/127.0.0.1 SANs. Recommend requiring TLS in any non-local deployment so room passwords never traverse plaintext.
- Coverage floor value (`COVER_MIN`) and whether to gate on total vs. per-package coverage — pick when the domain package stabilizes (start at 70, raise for `domain`).
- Whether to run Playwright E2E in CI on every push or only on a nightly/`main` job (E2E is slower); default: run on PRs touching `frontend/` or the WS protocol, plus nightly full run.
