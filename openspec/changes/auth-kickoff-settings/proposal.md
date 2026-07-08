## Why

The chat currently has no accounts (anyone joins as any name), no way for a host to remove a disruptive occupant, and no server-level policy controls. The UI already exposes Login/Signup/Kickoff and a Setting page as placeholders. This change makes those real: user accounts, host moderation, and configurable server policy — turning the demo into something operable.

## What Changes

- Add **user accounts**: Signup and Login backed by persisted users (SQLite/file), with hashed passwords. Login issues a JWT the client presents when joining a room.
- Add **guest policy**: a server setting decides whether unauthenticated (guest) users may use the service at all; when guests are disallowed, joining requires a valid login token.
- Add **host moderation (Kickoff)**: the room owner can remove another occupant; the target's WebSocket is closed and they leave the room (they may rejoin unless kicked again).
- Add **server settings** (configured at startup, shown read-only on the Setting page):
  1. Allow guests (unauthenticated users) to use the server, or require login.
  2. Enforce room passwords (require every room to be password-protected) or leave passwords optional.
  3. Room-number rule: 6–9 digits.
  4. Room-password rule: 6–9 characters, either digits-only or alphanumeric (configurable).
- Extend the WebSocket protocol with auth (token on join), a `kick` control envelope, and a `kicked` notification; extend the HTTP API with `/api/signup`, `/api/login`, and `/api/settings` (read-only).
- Extend the frontend: real Login/Signup forms, a functional Kickoff (host-only), and a Setting page that displays the effective server policy and validates room number/password inputs against the rules.

## Capabilities

### New Capabilities
- `user-auth`: Account signup/login, persisted users with hashed passwords, JWT issuance and verification, and guest-vs-authenticated join policy.
- `room-moderation`: Host-only kickoff of an occupant, including the protocol control message and the kicked-user notification/disconnect.
- `server-settings`: Startup-configured policy (guest access, enforce password, room-number rule, room-password rule) exposed read-only via API and the Setting page, and enforced on join.

### Modified Capabilities
- `chat-room`: Join now honors the guest/auth policy, the enforce-password policy, and the 6–9 digit room-number rule and configurable password rule.
- `realtime-signaling`: The `join` envelope carries an optional auth token; new `kick` (client→server) and `kicked` (server→client) envelope types are added.
- `chat-ui`: Login/Signup become real flows; Kickoff is wired for the host; the Setting page shows effective policy and enforces input rules.

## Impact

- New backend deps: a persistence layer (e.g. `modernc.org/sqlite` or a file store), a password hasher (`golang.org/x/crypto/bcrypt`), and a JWT library (`golang-jwt/jwt`).
- New/changed HTTP endpoints: `POST /api/signup`, `POST /api/login`, `GET /api/settings`.
- Protocol changes: `join` gains `token`; new `kick`/`kicked` types.
- Config surface: new env/config keys for the four settings plus a JWT signing secret and the user-store path.
- Frontend: new auth views, Setting page, host Kickoff control; `useChat`/protocol updates.
- Docs/deploy: document the new env vars; mount a writable path for the user store in Docker/K8s.
