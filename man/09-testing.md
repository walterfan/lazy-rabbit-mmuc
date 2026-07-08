# 09. Testing Strategy

<!-- maintained-by: human+ai -->

Tests are the acceptance contract. Local and CI share the same `make` targets.

## Test layers

| Layer | Location | Runner | What it covers |
|-------|----------|--------|----------------|
| Go unit | `internal/*/**_test.go` | `go test -race` | Domain rules, validation, envelope round-trip, metrics helpers |
| Go integration | `internal/transport/*_test.go` | `go test -race` | In-process WebSocket: join/roster/presence, ordering, kick, history, audio negotiation |
| SFU loopback | `internal/sfu/room_test.go` | `go test -race` | Two-peer RTP forwarding, no self-echo, teardown (loopback PeerConnections) |
| BDD | `internal/bdd/` (+ `features/*.feature`) | godog | Join, message ordering, password auth, kickoff scenarios |
| Frontend unit | `frontend/tests/*.test.ts` | Vitest | `useChat` (WS + audio via mocked `RTCPeerConnection`/`getUserMedia`), components |
| E2E | `frontend/tests/e2e/*.spec.ts` | Playwright | Two-context browser flows: join, messaging, password, kick, deep link |

## Running

```bash
make test           # go test -race with coverage (COVER_MIN=70)
make frontend-test  # vitest run
make e2e            # Playwright (boots backend :8750 + Vite :5173)
make verify-all     # everything
make loadtest       # MDD throughput/latency check vs docs/mdd-targets.md
```

## Key harness patterns (reuse these)

- **Transport tests** (`internal/transport/integration_test.go`): `newTestServer`,
  `dial`, `send`, `read`, `readType` (reads until a given envelope type, skipping
  others — important because join replays `history` then `roster`).
- **Audio tests** (`internal/transport/audio_test.go`): a Pion peer acts as the
  test client (offer → answer → ICE → connected). A `wsClient` serializes writes
  to mirror the server's single-writer rule; `pumpSignaling` owns all reads and
  forwards non-signaling envelopes to a channel for assertions.
- **SFU tests** (`internal/sfu/room_test.go`): loopback `RTCPeerConnection`s with
  a silence sample track; assert each peer receives the other's forwarded track.
- **Frontend audio** (`frontend/tests/useChat.test.ts`): inject `FakePC` and a
  fake `getUserMedia`; assert offer/answer/ICE/mute behavior without a browser.

## Coverage & MDD

- Backend coverage floor is enforced at **70%** (gated; excludes `cmd/server` and
  `internal/bdd`). Recent full runs: overall ~80% gated (sfu ~76%, transport ~82%).
- Metrics-driven acceptance targets live in `docs/mdd-targets.md`; `make loadtest`
  checks throughput and p95 latency against them.

## Living test-case maintenance

- **New feature** → add happy-path, edge, and error cases (Go integration and/or
  Vitest/E2E). Mirror protocol changes in both Go and TS tests.
- **Bug fix** → add a regression test capturing the scenario.
- **Architecture change** → review integration boundaries (e.g. the audio
  renegotiation path) for invalidated assumptions.
- **Per release** → re-run `make verify-all`; flag new modules lacking coverage.

## Notable regression already captured

- Audio **renegotiation**: an earlier publisher must hear a later joiner — covered
  by `internal/sfu/room_test.go` (`TestRoomForwardsBetweenTwoPeers`) after adding
  server-initiated renegotiation.
- Single-writer race: the audio test client serializes WS writes; verified under
  `-race`.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
