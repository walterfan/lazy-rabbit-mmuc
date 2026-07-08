# 03. Tech Stack

<!-- maintained-by: human+ai -->

Versions below are extracted from `go.mod` and `frontend/package.json` at the
`last_updated` commit. Refresh mechanically when dependencies change.

## Backend (Go)

- **Language / runtime**: Go **1.26.3** (`go.mod`)
- **Module**: `github.com/walterfan/lazy-rabbit-mmuc`

| Dependency | Version | Role |
|------------|---------|------|
| `github.com/gin-gonic/gin` | v1.12.0 | HTTP router / server |
| `github.com/gorilla/websocket` | v1.5.3 | WebSocket transport (`/ws`) |
| `github.com/pion/webrtc/v4` | v4.2.16 | WebRTC SFU (audio) |
| `github.com/pion/interceptor` | v0.1.45 | RTP/RTCP interceptors |
| `github.com/pion/ice/v4` | v4.2.7 | ICE / UDP mux |
| `github.com/pion/rtp` | v1.10.3 | RTP packet handling |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | JWT issue/verify (auth) |
| `github.com/prometheus/client_golang` | v1.23.2 | Metrics collectors |
| `github.com/prometheus/client_model` | v0.6.2 | Metrics model |
| `golang.org/x/crypto` | v0.53.0 | Password hashing |
| `modernc.org/sqlite` | v1.53.0 | Pure-Go SQLite (user store) |
| `github.com/cucumber/godog` | v0.15.1 | BDD test runner |

## Frontend (Vue 3)

- **Runtime**: Node **22+** (dev/build); Vite dev server on `:5173`

| Dependency | Version | Role |
|------------|---------|------|
| `vue` | ^3.5.13 | UI framework |
| `vite` | ^6.0.5 | Build / dev server |
| `typescript` | ^5.7.2 | Types |
| `vue-tsc` | ^2.2.0 | Type-check `.vue` |
| `tailwindcss` | ^3.4.17 | Styling |
| `postcss` / `autoprefixer` | ^8.4.49 / ^10.4.20 | CSS pipeline |
| `vitest` | ^2.1.8 | Unit tests |
| `jsdom` | ^25.0.1 | Test DOM environment |
| `@playwright/test` | ^1.49.1 | E2E tests |
| `eslint` | ^9.17.0 | Lint |
| `prettier` | ^3.4.2 | Format |

## Tooling & infra

- **Build/orchestration**: `Makefile` (backend gates, frontend gates, E2E, dev,
  loadtest); `start.sh` / `stop.sh` run scripts; `generate-certs.sh` for TLS.
- **Lint boundaries**: `golangci-lint` with `depguard` (`.golangci.yml`).
- **Containers**: multi-stage `deploy/Dockerfile`, `deploy/docker-compose.yaml`.
- **Kubernetes**: `deploy/k8s/{deployment,service,ingress}.yaml`.
- **Spec-driven docs**: `openspec/` (changes + specs).

## Notable choices

- **Pure-Go SQLite** (`modernc.org/sqlite`) — no CGo, keeps the build simple and
  the image small.
- **Single muxed UDP port** for SRTP via Pion `SetICEUDPMux` — one port to expose
  instead of an ephemeral range.
- **No vue-router** — the SPA uses view-state + a small URL parser for
  `/rooms/<number>` deep links.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
