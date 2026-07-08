# 07. Conventions

<!-- maintained-by: human+ai -->

These conventions are enforced or documented in `AGENTS.md`, `.golangci.yml`,
and the frontend tooling. Follow them for changes to pass the quality gate.

## Go

- **Errors**: wrap with `fmt.Errorf("...: %w", err)`; never `_ = err`. No `panic`
  in library code (only `main`/init "can't start" cases). Domain sentinel errors
  (`ErrValidation`, `ErrNameTaken`, `ErrUnauthorized`, …) are classified with
  `errors.Is`.
- **Concurrency**:
  - Room state is owned by a single hub goroutine; connection goroutines
    communicate via channels only.
  - **All socket writes go through the one writer goroutine** — gorilla/websocket
    forbids concurrent writes.
  - **Pion callbacks** (`OnTrack`, `OnICECandidate`, …) run on Pion goroutines;
    they must never touch hub state or the socket directly — bridge them onto the
    hub via `h.cmds` and let the single writer emit.
  - Every goroutine has a clear exit path. Tests run under `-race`.
- **Boundaries (depguard)**: `internal/domain/**` must not import `gin`,
  `net/http`, `gorilla/websocket`, or `pion/webrtc`. All WebRTC/Pion code lives
  in `internal/sfu/`.
- **Protocol**: one JSON `Envelope` type; unknown/reserved types return an
  `error` envelope without dropping the connection. New fields are additive
  (`omitempty`) and mirrored in `frontend/src/protocol.ts`.
- **Dependencies**: prefer the standard library; new deps need a reason. Run
  `go mod tidy`; the `go.mod`/`go.sum` diff must be intentional (`make tidy-check`).

## Frontend (Vue 3 + TS)

- Components are PascalCase `*.vue`; reusable logic goes in `useX.ts` composables.
- `useChat` is the single protocol-isolation layer (WS + WebRTC); inject
  `RTCPeerConnection`/`getUserMedia`/WebSocket factories so logic is unit-testable.
- Templates use `data-test="..."` hooks for unit and E2E selectors.
- Gate: ESLint (`--max-warnings 0`) + Prettier `--check` + `vue-tsc` +
  Vitest. Fix lint with `eslint --fix` and format with `prettier --write`.

## Protocol sync rule

Any change to `Envelope` (Go) **must** be mirrored in `protocol.ts` (TS) with
identical JSON field names. Keep type constants (`Type*` / `EnvType`) aligned.

## Ports & config

- Default listen port is **`:8750`** (`ADDR` overrides). Frontend dev proxy,
  Playwright, Docker, and k8s all reference this port — change them together.
- Configuration is env-var driven; see [00. Overview](00-overview.md) and the
  README table.

## Standard pattern to follow before extending

Read `internal/transport/conn.go` `serveConn()` first: validate in the read loop
→ send a command to the hub → hub mutates domain and broadcasts → single writer
emits. New message types and audio commands follow this same shape.

## Harness rules (from AGENTS.md)

- Do not fabricate packages, functions, or command output; say when unsure.
- Ask before changing behavior/interfaces/protocol shape.
- Small, surgical diffs; follow existing style; no unrelated refactors.
- Prove completion: run `make verify` and report results before claiming done.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
