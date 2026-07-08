## 1. Settings & domain rules (pure, TDD)

- [x] 1.1 Add a `Settings` value object to `internal/domain` (allow-guests, enforce-password, password-rule enum {digits, alphanumeric}); load defaults
- [x] 1.2 Table-driven tests + impl: room-number rule = 6–9 digits (spec: server-settings room-number rule)
- [x] 1.3 Table-driven tests + impl: room-password rule = 6–9 chars, digits-only vs alphanumeric per setting (spec: server-settings password rule)
- [x] 1.4 Table-driven tests + impl: enforce-password on create (reject empty password when enforced) (spec: enforce-room-password)
- [x] 1.5 Wire the new validators into `Room`/registry create/join paths, keeping `domain` framework-free (depguard)

## 2. Settings loading & API

- [x] 2.1 Load settings from env/config at startup (ALLOW_GUESTS, ENFORCE_ROOM_PASSWORD, ROOM_PASSWORD_RULE) with documented defaults (spec: startup-configured settings)
- [x] 2.2 Add `GET /api/settings` returning the read-only policy, excluding secrets (spec: settings exposed read-only)
- [x] 2.3 Test: settings endpoint returns the four effective values and no secret keys

## 3. Auth package (persistence, hashing, JWT)

- [x] 3.1 Create `internal/auth` with a `UserStore` interface and a `modernc.org/sqlite` implementation (Create, FindByName); auto-create/migrate the DB at `USER_DB_PATH`
- [x] 3.2 Implement password hashing with bcrypt; never store/log plaintext — tests first (spec: user signup hashing)
- [x] 3.3 Implement JWT sign/verify (HS256, sub+exp) with `JWT_SECRET`; require secret when guests disabled, ephemeral+warn otherwise — tests first (spec: token verification)
- [x] 3.4 Table-driven tests: signup (success, duplicate, invalid), login (success, wrong password, unknown user) (spec: user-auth)
- [x] 3.5 Test: account persists across a store reopen (spec: persisted user store)

## 4. Auth HTTP endpoints

- [x] 4.1 Add `POST /api/signup` (username, password) → success/conflict/validation (spec: user signup)
- [x] 4.2 Add `POST /api/login` (username, password) → `{token}` or auth error (spec: user login issues a token)
- [x] 4.3 Integration tests for signup→login→token issuance

## 5. Join handshake auth policy

- [x] 5.1 Extend the `join` envelope with an optional `token` field (spec: realtime-signaling token)
- [x] 5.2 On join: verify token when present; when guests disabled require a valid token and take the name from `sub`; when guests enabled allow anonymous name (spec: guest join policy, chat-room auth)
- [x] 5.3 Apply room-number + password rules and enforce-password on the join path (spec: chat-room rules)
- [x] 5.4 Integration tests: guest allowed/blocked, authenticated name from token, invalid token keeps connection open

## 6. Kickoff (room-moderation)

- [x] 6.1 Add a `kick` command to the room hub; authorize owner-only, reject self-kick and unknown target (spec: room-moderation authority)
- [x] 6.2 Send a `kicked` envelope to the target through its writer, then remove and close its socket; broadcast presence (spec: host may kick, kicked notification)
- [x] 6.3 Add `kick` (client→server) and `kicked` (server→client) envelope types (spec: realtime-signaling kick/kicked)
- [x] 6.4 Integration tests: host kicks participant (target notified + disconnected + presence), non-host rejected, self/unknown rejected, rejoin after kick

## 7. Frontend — auth

- [x] 7.1 Add `useAuth()` composable: signup/login calls, token storage, login state; wire to `NavBar` (spec: real login/signup)
- [x] 7.2 Build Login and Signup forms/views with error display (spec: auth error surfaced)
- [x] 7.3 Include the token in `useChat.join` when logged in (spec: token used on join)
- [x] 7.4 Vitest: login stores token, signup→login, error surfaced, join sends token

## 8. Frontend — settings & moderation

- [x] 8.1 Add `SettingsView` that fetches `/api/settings` and displays the four settings read-only (spec: setting page displays policy)
- [x] 8.2 Validate room number (6–9 digits) and password (rule from settings) in `EntryScreen`; block Join on invalid input (spec: client-side rule validation)
- [x] 8.3 Wire host Kickoff to send a `kick` envelope for the selected occupant; hide for non-owners (spec: functional host kickoff)
- [x] 8.4 Handle incoming `kicked` envelope: return to entry screen with a message (spec: kicked user returns to entry)
- [x] 8.5 Vitest/component: settings render, entry-screen rule validation, kickoff emits kick, kicked returns to entry

## 9. Config, docs, deploy

- [x] 9.1 Document new env vars (ALLOW_GUESTS, ENFORCE_ROOM_PASSWORD, ROOM_PASSWORD_RULE, JWT_SECRET, USER_DB_PATH) in README
- [x] 9.2 Update Docker/K8s: writable volume for USER_DB_PATH and the new env vars (default guests-allowed preserves current behavior)
- [x] 9.3 `go mod tidy`; confirm new deps (sqlite, bcrypt, jwt) are intentional and depguard boundaries hold

## 10. Acceptance (harness)

- [x] 10.1 godog feature(s): auth join policy (guest allowed/blocked), kickoff (host-only, notify+disconnect, rejoin)
- [x] 10.2 Playwright E2E: signup→login→join with token; host kicks a second context which returns to entry; Setting page shows policy; entry-screen rejects a 3-digit room number
- [x] 10.3 Run `make verify-all`; confirm coverage floor holds and all spec scenarios map to a passing test
