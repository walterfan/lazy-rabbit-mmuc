# 13. How to Use This Documentation for AI

<!-- maintained-by: human+ai -->

This PKB is optimized for an AI agent to locate code, understand architecture,
execute workflows, and verify changes like a human engineer.

## Progressive reading order

**Round 1 — orient (read fully):**
1. [00. Project Overview](00-overview.md) — what it is, users, deployment.
2. [04. Repository Map](04-repo-map.md) — where code lives, entry points.
3. [02. Architecture](02-architecture.md) — C4 view and the actor/single-writer
   invariant.

**Round 2 — understand the flows:**
4. [06. Workflows](06-workflows.md) — join, message, leave/kick, audio
   negotiation sequences.
5. [05. Data and API](05-data-and-api.md) — the `Envelope` protocol and HTTP API.
6. [07. Conventions](07-conventions.md) — the rules a change must satisfy.

**Round 3 — change safely:**
7. [09. Testing Strategy](09-testing.md) — how to verify; reuse the harness
   patterns.
8. [08. Build](08-build.md) and [10. Runbook](10-runbook.md) — build, run, debug.
9. [11. Observability](11-observability.md) — metrics to confirm behavior.

## Golden rules for this codebase

1. **Follow the actor path**: read `internal/transport/conn.go` `serveConn()`.
   Validate in the read loop → send a `hubCmd` → the hub mutates `domain.Room`
   and broadcasts → the single `writeLoop` emits. Never write to the socket or
   touch room state from another goroutine.
2. **Pion callbacks bridge via `h.cmds`** — never touch hub state or the socket
   directly (they run on Pion goroutines). Verify under `go test -race`.
3. **Respect layer boundaries**: no `gin`/`net/http`/`gorilla/websocket`/
   `pion/webrtc` in `internal/domain/**` (depguard). All WebRTC in `internal/sfu/`.
4. **Keep the protocol in sync**: any `Envelope` change in Go must mirror in
   `frontend/src/protocol.ts` with identical JSON field names.
5. **Prove completion**: run `make verify` (and `make verify-all` for frontend/
   E2E) and report results before claiming done.

## Where to look for common tasks

| Task | Start here |
|------|-----------|
| Add a message/envelope type | `internal/transport/envelope.go` + `conn.go` + `hub.go`, then `protocol.ts` |
| Change room rules | `internal/domain/room.go` (+ `domain_test.go`) |
| Touch audio/SFU | `internal/sfu/room.go`, `api.go`; hub wiring in `hub.go` |
| Add a metric | `internal/metrics/metrics.go`, wire from `hub.go`/`sfu` |
| Frontend behavior | `frontend/src/composables/useChat.ts`, components |
| Deploy/config | `deploy/`, `cmd/server/main.go` env parsing |

## Verification checklist for AI-made changes

- [ ] `make verify` passes (fmt, vet, build, tidy-check, lint/depguard, race+cover).
- [ ] `make frontend-verify` passes if the frontend changed.
- [ ] `make verify-all` (E2E) passes for protocol/UI changes.
- [ ] Protocol changes mirrored in Go + TS.
- [ ] New behavior has tests (unit + integration/E2E as appropriate).
- [ ] Relevant PKB pages refreshed (repo map, data/API, workflows).

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
