# 00. Project Overview

<!-- maintained-by: human+ai -->

## What it is

**lazy-rabbit-mmuc** is a simple multi-user chat (XMPP-MUC-style rooms) with
real-time **text** over a WebSocket, plus group **audio talk** delivered by a
server-side **WebRTC/Pion SFU** signaled over the same WebSocket. It ships as a
single Go binary that also serves the built Vue frontend.

## Product scope

- Join a room by **room number** (6–9 digits) + a **name** (unique per room).
  The first joiner becomes the **host** and may set an optional **room password**.
- **Real-time text chat** with server-assigned message ordering (sequence
  numbers), bounded per-room message **history** replayed to late joiners, and
  live **presence** (online/offline).
- **Audio talk**: any occupant can "Join Audio" to publish one Opus mic track;
  the server SFU forwards it to the other occupants. Client-side mute; per-occupant
  audio indicator.
- **Moderation**: the host can kick occupants; kicked users return to the entry
  screen.
- **Accounts (optional)**: signup/login issue a JWT the client presents on join.
  Guests are allowed by default.
- **Deep links**: `/rooms/<number>` opens the entry screen prefilled with the
  room number.
- Prometheus metrics at `/metrics`; health at `/healthz`.

## Users

- **End users** — anyone joining a room to chat or talk; hosts who moderate.
- **Operators** — run the single binary (or container/k8s), configure policy
  (guests, password rules) and audio ICE (STUN/TURN, UDP mux) via env vars.
- **Developers / AI agents** — extend the chat protocol, domain rules, SFU, or
  frontend.

## Deployment model

- **Single artifact**: the backend serves the built frontend from `STATIC_DIR`.
- **HTTP or HTTPS/WSS** (cert-gated). HTTPS/WSS is required in the browser for
  microphone capture (audio).
- **State is in-memory per process** (ephemeral chat). Rooms live only while
  occupied and are auto-removed when the last live connection leaves. The only
  persisted data is the optional SQLite **user store** for accounts.
- **Single-pod / `replicas: 1`**: room, occupant, and SFU state are per-process;
  horizontal scaling is a documented non-goal until a shared `RoomRegistry`
  (e.g. Redis) and multi-pod SFU strategy exist.

## Top-level summary

| Aspect | Summary |
|--------|---------|
| Backend | Go 1.26 + Gin; per-room actor hub; single-writer WebSocket loop |
| Audio | Pion WebRTC v4 SFU (`internal/sfu/`); Opus, single muxed UDP port |
| Frontend | Vue 3 + Vite + Tailwind SPA; `useChat` / `useAuth` composables |
| Protocol | One JSON `Envelope` over `/ws` for text, presence, and audio signaling |
| Persistence | In-memory chat; SQLite only for user accounts |
| Default port | `:8750` (override with `ADDR`) |

## Related documents

- [02. Architecture](02-architecture.md) — C4 view of the system
- [04. Repository Map](04-repo-map.md) — where the code lives
- [06. Workflows](06-workflows.md) — join, message, audio flows
- `docs/phase2-webrtc-sfu.md` (repo) — audio (Pion SFU) design and how to run

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
