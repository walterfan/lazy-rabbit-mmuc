# 04. Repository Map

<!-- maintained-by: human+ai -->

## Directory tree (source-relevant)

```
lazy-rabbit-mmuc/
├── cmd/server/            # program entrypoint (wiring only)
│   └── main.go            # env config, server construction, TLS-gated run
├── internal/
│   ├── domain/            # pure chat rules (no web/pion imports)
│   │   ├── domain.go      # Role, Presence, Occupant, Message, Limits, Settings
│   │   ├── room.go        # Room: Join/Leave/MarkOffline/NewMessage/History
│   │   ├── registry.go    # RoomRegistry interface + in-memory MemRegistry
│   │   └── validate.go    # room-number / name / password validation
│   ├── transport/         # Gin routes, WS upgrade, protocol, hub actor
│   │   ├── server.go      # Server, Config/DefaultConfig, Routes, getOrCreateHub
│   │   ├── conn.go        # serveConn read loop + single writeLoop; type routing
│   │   ├── hub.go         # per-room actor: cmds, handlers, deliver/deliverTo
│   │   └── envelope.go    # the single JSON Envelope type + Type* constants
│   ├── sfu/               # all Pion/WebRTC code (audio)
│   │   ├── api.go         # shared webrtc.API: Opus MediaEngine, SetICEUDPMux
│   │   └── room.go        # RoomSFU + peerState: offer/answer/ICE, RTP fan-out
│   ├── auth/              # accounts (optional)
│   │   ├── service.go     # signup/login orchestration
│   │   ├── store.go       # SQLite user store
│   │   └── token.go       # JWT issue/verify
│   ├── metrics/           # Prometheus collectors
│   │   └── metrics.go
│   └── bdd/               # godog BDD features + steps
│       ├── steps_test.go
│       └── features/      # *.feature (join, message-ordering, password, kickoff)
├── frontend/
│   ├── src/
│   │   ├── main.ts        # Vue app bootstrap
│   │   ├── App.vue        # top-level view state + URL/room deep-link wiring
│   │   ├── protocol.ts    # Envelope/types mirror of the Go wire protocol
│   │   ├── components/    # EntryScreen, ChatScreen, NavBar, Auth/Settings, Footer
│   │   └── composables/   # useChat (WS + WebRTC), useAuth (JWT)
│   └── tests/             # Vitest unit tests + tests/e2e Playwright specs
├── scripts/loadtest/      # MDD load generator
├── deploy/                # Dockerfile, docker-compose.yaml, k8s/, README.md
├── docs/                  # mdd-targets.md, phase2-webrtc-sfu.md (non-PKB)
├── openspec/              # spec-driven change proposals + specs
├── man/                   # THIS Project Knowledge Base
├── Makefile               # build/test/lint/verify/dev/loadtest targets
├── start.sh / stop.sh     # run scripts (default :8750; --tls for HTTPS/WSS)
└── generate-certs.sh      # self-signed cert generator for TLS
```

## Entry points

| Entry point | File | Notes |
|-------------|------|-------|
| Server `main` | `cmd/server/main.go` | Reads env, builds `transport.Server`, runs Gin (HTTP or TLS) |
| HTTP routes | `internal/transport/server.go` `Routes()` | `/ws`, `/api/settings`, `/api/signup`, `/api/login`, `/metrics`, `/healthz`, static |
| WebSocket loop | `internal/transport/conn.go` `serveConn()` | Read loop → hub commands; single writer |
| Room actor | `internal/transport/hub.go` `run()` | One goroutine per room |
| SFU | `internal/sfu/api.go` `NewAPI()`, `room.go` `HandleOffer()` | Audio negotiation + forwarding |
| Frontend bootstrap | `frontend/src/main.ts` → `App.vue` | SPA; `useChat` drives WS + WebRTC |

## Important modules & layering

- **Dependency direction**: `transport` and `sfu` depend on `domain`; `domain`
  depends on neither (enforced by `depguard`). `cmd/server` wires everything.
- **Protocol mirror**: `internal/transport/envelope.go` (Go) and
  `frontend/src/protocol.ts` (TS) must stay in sync — same JSON field names.
- **Tests** live beside code (`*_test.go`), plus `internal/bdd/` for BDD and
  `frontend/tests/` for Vitest + Playwright.

## Naming conventions (observed)

- Go packages are lower-case, single-word (`domain`, `transport`, `sfu`, `auth`).
- One actor concept per file in `transport` (`conn.go`, `hub.go`, `server.go`,
  `envelope.go`).
- Vue components are PascalCase `*.vue`; composables are `useX.ts`.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
