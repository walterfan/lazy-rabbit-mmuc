## 1. Project scaffolding (M0)

- [x] 1.1 Initialize Go module (`go mod init`) with a `cmd/server` entrypoint and `internal/` layout for `domain`, `transport`, `metrics`
- [x] 1.2 Add backend dependencies: `gin-gonic/gin`, `gorilla/websocket` (or Gin-native WS), `prometheus/client_golang`; reserve `pion/webrtc` for Phase 2 (not imported yet)
- [x] 1.3 Scaffold frontend with Vite + Vue 3 + TypeScript, add Tailwind CSS, and verify dev server runs
- [x] 1.4 Define metrics-driven acceptance targets (MDD) in a short doc: broadcast p95 < 50ms local, sustain 200 msgs/sec in a 10-occupant room, gauge accuracy within one scrape interval
- [x] 1.5 Add `GET /healthz` returning 200 and confirm the app loads a blank entry screen (M0 walking skeleton)

## 2. Harness & quality gates (M0 — set up before feature work)

- [x] 2.1 Write root `AGENTS.md`: context map (`cmd/`, `internal/domain|transport|metrics`, `frontend/`), Go rules (error `%w` wrapping, no `_ = err`, `ctx` first arg, goroutine exit paths, no lib `panic`), and a sample handler
- [x] 2.2 Add backend `Makefile` `verify` target: `gofmt -l` (fail if non-empty), `go vet ./...`, `go build ./...`, `go mod tidy` + `git diff --exit-code go.mod go.sum`, `go test -race -coverprofile=cover.out ./...`, coverage floor check (`COVER_MIN=70`)
- [x] 2.3 Add `.golangci.yml` enabling `errcheck`, `errorlint`, `govet`, `staticcheck`, `gosec`, `bodyclose`, `noctx`, `contextcheck`, `depguard`; wire `golangci-lint run` into `make verify`
- [x] 2.4 Configure `depguard` boundary rules: `domain` must not import `gin`/`net/http`; `transport` must not import another domain's internals; enforce DDD layering
- [x] 2.5 Add `godog` BDD scaffolding under `features/` with a shared step registry (feature files added per milestone)
- [x] 2.6 Frontend harness: configure `eslint`, `prettier --check`, `vue-tsc --noEmit`, and `vitest`; add `npm run verify` running all four
- [x] 2.7 Frontend E2E: add Playwright with a fixture that boots the Go server and opens two browser contexts against the same room
- [x] 2.8 Add a top-level combined gate (`make verify` or `just verify`) running backend verify + frontend verify + Playwright E2E; wire the same target into CI (`.github/workflows/verify.yml` or GitLab CI) so any red blocks merge

## 3. Domain layer (DDD, TDD) — M1/M2/M3

- [x] 3.1 Define domain types: `Room` (keyed by room number), `Occupant` (name, role), `Message` (seq, sender, room, ts, body), `Role` (owner/participant) (M1)
- [x] 3.2 Define `RoomRegistry` interface and an in-memory implementation keyed by room number (M1)
- [x] 3.3 Table-driven tests + impl: room number validation (non-empty, max length) (spec: chat-room room number) (M1)
- [x] 3.4 Table-driven tests + impl: auto-create-on-first-join and join-existing (spec: chat-room auto-creation) (M1)
- [x] 3.5 Table-driven tests + impl: name required + per-room uniqueness with conflict rejection; same name allowed in different rooms (spec: chat-room name) (M1)
- [x] 3.6 Table-driven tests + impl: role assignment (first occupant = owner, others = participant) (spec: chat-room roles) (M1)
- [x] 3.7 Table-driven tests + impl: empty-room cleanup when last occupant leaves (spec: chat-room cleanup) (M1)
- [x] 3.8 Table-driven tests + impl: per-room monotonic sequence numbering and message metadata stamping (spec: text-messaging metadata + ordering) (M2)
- [x] 3.9 Table-driven tests + impl: message body validation (empty + oversized) (spec: text-messaging validation) (M2)
- [x] 3.10 Table-driven tests + impl: optional room password set by host, verify on join (open/correct/wrong/missing) (spec: chat-room password) (M3)

## 4. Room hub concurrency (M1/M2)

- [x] 4.1 Implement actor-per-room hub goroutine owning occupant map with a command channel (join/leave/message); each goroutine has an explicit exit path (M1)
- [x] 4.2 Implement presence broadcast on join and leave (spec: chat-room presence) (M1)
- [x] 4.3 Implement message broadcast to all occupants including sender, in sequence order (spec: text-messaging send/broadcast/ordering) (M2)
- [x] 4.4 Implement reject-non-occupant message path (spec: text-messaging non-occupant) (M2)
- [x] 4.5 Add per-connection buffered send channels with drop-or-disconnect backpressure policy; verify under `go test -race` (M2)

## 5. WebSocket transport & protocol — realtime-signaling (M1/M2/M3)

- [x] 5.1 Define JSON envelope type with fields `type,room,nick,password,body,seq,ts,occupants` and encode/decode helpers — tests first (M1)
- [x] 5.2 Expose Gin WebSocket endpoint and upgrade handler (spec: WS connection endpoint) (M1)
- [x] 5.3 Implement join handshake: require `join` (room + name, optional password) before `message`, reply `roster` on success / `error` on failure, keep connection open on failure — tests first (spec: join handshake) (M1/M3)
- [x] 5.4 Route envelope types: `join`, `leave`, `message`; reject unknown/reserved types with `error` without disconnect (spec: envelope types + extensibility) (M1/M5)
- [x] 5.5 Handle malformed / non-JSON frames gracefully with `error`, keep connection open (spec: malformed frame handling) (M1)
- [x] 5.6 Implement ping-pong keepalive + read deadline; remove occupant on connection loss within timeout (spec: chat-room connection loss) (M1)

## 6. Observability — MDD (M4)

- [x] 6.1 Add Prometheus registry and expose `/metrics` endpoint (spec: metrics endpoint) (M0/M4)
- [x] 6.2 Add gauges for active rooms and connected occupants, wired to domain events (spec: room/occupant gauges) (M4)
- [x] 6.3 Add counters for messages broadcast and connections accepted (spec: message/connection counters) (M4)
- [x] 6.4 Verify gauges/counters against a scripted scenario matching the MDD acceptance targets (spec: metrics-driven acceptance signals) (M4)

## 7. Frontend — chat-ui (M0/M1/M2/M3)

- [x] 7.1 Implement `useChat()` composable wrapping the WebSocket and envelope protocol with reactive occupants + messages; Vitest with mocked WebSocket (M1)
- [x] 7.2 Build entry screen: room-number input, name input, optional password input, single Join action; disable Join until room + name valid (password optional) (spec: entry screen) (M0/M1/M3)
- [x] 7.3 On Join, open WS and send `join` (with password if present); switch to chat screen on `roster`, populate occupant list (spec: transition on join) (M1)
- [x] 7.4 Show inline error and stay on entry screen on `error` (spec: display join errors) (M1/M3)
- [x] 7.5 Build chat screen: composer to send `message`, scrolling message list rendering sender + body (spec: message send/display) (M2)
- [x] 7.6 Update occupant list live on `presence` join/leave (spec: live occupant list) (M1)
- [x] 7.7 Style entry and chat screens with Tailwind CSS
- [x] 7.8 Vitest component tests mirroring chat-ui spec scenarios (disabled Join, error render, occupant updates, message render) (M1/M2/M3)

## 8. Milestone acceptance — end-to-end harness (godog + Playwright)

- [x] 8.1 M0: Playwright smoke — app loads; entry screen shows room/name/password inputs and disabled Join; `go test -race -cover` + `golangci-lint` + frontend `verify` all green
- [x] 8.2 M1: godog `join.feature` (duplicate-name rejection, presence on disconnect) + in-process WS integration test (two clients join → roster → leave) + Playwright (two contexts join room `1234`, each sees the other, one leaves and roster updates)
- [x] 8.3 M2: godog `message-ordering.feature` + in-process WS integration test (consistent seq ordering across clients) + Playwright (A sends, B receives with sender; interleaved messages have identical ordering on both)
- [x] 8.4 M3: godog `password-auth.feature` (open/correct/wrong/missing) + integration test (rejected join keeps socket open) + Playwright (host sets password; second context: correct=admitted, wrong=error+stays, retry=admitted)
- [x] 8.5 M4: run load script (10 occupants, 200 msgs/sec), scrape `/metrics`, assert msgs/sec rate and gauge accuracy meet D8 thresholds; `make verify` stays green
- [x] 8.6 M5: table-driven + Playwright test that a `webrtc-offer` returns `error` while text/presence keep flowing
- [x] 8.7 Confirm every spec scenario (chat-room, text-messaging, realtime-signaling, chat-observability, chat-ui) maps to at least one passing test or feature; combined `make verify` green end to end
- [x] 8.8 Decide and implement frontend serving: embed built assets in Go binary via `embed` or serve separately (resolve design open question)

## 9. Phase 2 groundwork (audio via Pion SFU — not implemented in this change) (M5)

- [x] 9.1 Reserve envelope types `webrtc-offer`, `webrtc-answer`, `webrtc-ice` for client<->SFU signaling and confirm unknown-type handling returns `error` cleanly (spec: extensibility)
- [x] 9.2 Document the Pion SFU plan: audio media over WebRTC/SRTP to a server-side SFU, signaling reused over the existing WebSocket; confirm text remains WebSocket-only (no DataChannel)
