## Context

Builds on the `text-chat-muc` change (Go + Gin backend with a per-room actor hub, in-memory room state; Vue 3 frontend). This change adds accounts, host moderation, and startup policy. Users must persist across restarts (unlike ephemeral room state), so this introduces the project's first persistence. The Setting page is read-only; policy is fixed at boot.

Decisions confirmed with the requester: persisted users (SQLite/file), host-only kickoff that disconnects the target (rejoin allowed), settings from env/config shown read-only, and a configurable room-password charset (digits-only or alphanumeric), length 6–9.

## Goals / Non-Goals

**Goals:**
- Signup/Login with hashed passwords, persisted so accounts survive restart.
- JWT issued on login, verified on WebSocket join; occupant identity comes from the token when guests are disabled.
- A guest-access switch: allow anonymous use or require login.
- Host-only kickoff: remove an occupant, notify them, close their socket.
- Four startup settings (allow-guests, enforce-password, room-number rule, room-password rule) enforced on join and exposed read-only.
- Client-side rule validation mirroring the server rules (defense in depth, better UX).

**Non-Goals (this change):**
- Roles/permissions beyond owner-vs-participant (no admin console, no per-user room ownership transfer).
- Runtime-editable settings or an admin API to mutate policy.
- Bans/cooldowns (kicked users may rejoin immediately).
- OAuth/SSO/email verification/password reset.
- Multi-node/shared state — still single process; only the user store is persistent.

## Decisions

### D1: Persistence via SQLite (pure-Go driver)
Use `modernc.org/sqlite` (cgo-free) behind a `UserStore` interface (`Create`, `FindByName`). Rationale: single-file, no external service, cgo-free keeps the static Docker build. Alternative: a JSON/flat file — rejected because concurrent signup/login needs safe writes and lookups; SQLite handles this with less custom code. The interface keeps a file or Postgres impl open later. DB path is configurable (`USER_DB_PATH`, default `./data/users.db`); Docker/K8s mount a writable volume.

### D2: Password hashing with bcrypt
`golang.org/x/crypto/bcrypt` with a sensible cost. Never store or log plaintext. Rationale: standard, salted, adaptive. Alternative: argon2 — fine but bcrypt is simpler and sufficient here.

### D3: JWT via golang-jwt, HS256
Login returns an HS256 JWT (`sub`=username, `exp`) signed with `JWT_SECRET` (required when guests are disabled; a random per-process secret is generated with a warning if unset in guest-allowed mode). The WS `join` carries the token; the server verifies signature+expiry and derives the occupant name from `sub`. Rationale: stateless, no server session store, works cleanly over the existing WS handshake. Trade-off: no server-side revocation — acceptable given short expiry and the ephemeral nature of chat.

### D4: Auth lives in a new `internal/auth` package; domain stays pure
`internal/auth` owns the user store, hashing, and token sign/verify. `internal/domain` remains framework-free and gains only pure validation for the new rules (room-number 6–9 digits, password charset/length) plus a settings value object. Transport wires auth into the join handshake and the HTTP routes. Rationale: preserves the depguard boundary (`domain` imports no gin/net/http/sqlite).

### D5: Settings as an immutable value object
A `Settings` struct (allow-guests bool, enforce-password bool, room-number rule, password rule enum {digits, alphanumeric}) loaded once at startup from env/config, passed into the domain validators and the transport layer. Exposed via `GET /api/settings` (no secrets). Rationale: matches "read-only Setting page"; immutability avoids mid-flight policy races.

### D6: Kickoff over the existing hub
Add a `kick` command to the room hub (like join/leave/message). The hub verifies the requester is the owner and the target exists and is not the requester, sends a `kicked` envelope to the target through its single writer, then removes it and closes its socket, broadcasting presence. Rationale: reuses the actor model so kicking is race-free; the target's read loop observes the close and exits. The kicked user may rejoin (no ban state).

### D7: Protocol extensions (backward compatible)
`join` gains optional `token`. New envelope types `kick` (client→server, names target) and `kicked` (server→client). Unknown types still return `error` without dropping the connection (existing rule). Rationale: additive, keeps older behavior intact.

### D8: HTTP API surface
`POST /api/signup` and `POST /api/login` (JSON body: username, password) return JSON (login returns `{token}`); `GET /api/settings` returns the read-only policy. These sit alongside `/ws`, `/metrics`, `/healthz`. Rationale: simple REST for the non-realtime auth flows; the realtime path stays on the WS.

### D9: Frontend auth + settings
A small `useAuth()` composable holds the token (in memory; optionally `localStorage`), calls `/api/signup` and `/api/login`, and exposes login state to `NavBar`. `useChat.join` includes the token when present. A `SettingsView` fetches `/api/settings` and shows the policy read-only; `EntryScreen` validates room number/password against the fetched rules before Join. Kickoff sends a `kick` envelope; a `kicked` envelope routes the user back to the entry screen with a message. Rationale: turns the existing placeholders into real flows with minimal surface area.

## Risks / Trade-offs

- **New persistence + writable path in containers** → Document `USER_DB_PATH` and mount a volume; default to a local `./data` dir. Without a writable mount, signup fails loudly at startup (fail fast, clear error).
- **JWT secret management** → Require `JWT_SECRET` when guests are disabled; generate an ephemeral one (with a startup warning) otherwise so tokens don't survive restart silently. Never expose it via `/api/settings`.
- **No token revocation** → Short expiry mitigates; documented non-goal. A future change can add a denylist.
- **Kicked user rejoins immediately** → Accepted (no bans this phase); host can re-kick. Note for a future moderation change.
- **Client vs server rule drift** → Server is authoritative; the client mirrors rules only for UX. Both read the same `/api/settings`, and server-side validation is the enforcement point (tested independently).
- **Guest names still unauthenticated** → When guests are allowed, name uniqueness is per-room only (unchanged); when guests are disabled, names come from verified tokens.

## Migration Plan

Additive. New env/config: `ALLOW_GUESTS`, `ENFORCE_ROOM_PASSWORD`, `ROOM_NUMBER_RULE` (fixed 6–9 digits; documented), `ROOM_PASSWORD_RULE` (`digits`|`alphanumeric`), `JWT_SECRET`, `USER_DB_PATH`. On first run the user DB is created/migrated automatically. Rollback = deploy the prior binary; the user DB file is forward-only but harmless if unused. Docker/K8s: add a writable volume for the DB and set the new env vars (default guests-allowed keeps current behavior).

## Open Questions

- Should tokens be stored in `localStorage` (survive refresh) or memory only (safer)? Leaning memory with an opt-in remember-me later.
- bcrypt cost and JWT expiry concrete values — pick during implementation (e.g., cost 10, 24h expiry).
- Should `enforce-room-password` also retroactively reject joining a pre-existing open room, or only affect creation? Proposed: applies at create time; existing open rooms in-process remain joinable until emptied (documented).
