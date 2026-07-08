# 0001. Use a server-side SFU (Pion) for audio, not a client mesh

<!-- maintained-by: human+ai -->

- **Status**: accepted
- **Date**: 2026-07-08
- **Deciders**: Walter Fan

## Context

<!-- HUMAN-AUTHORED: confirm/adjust the forces below. -->

The app already runs group text chat through a per-room actor hub over a single
WebSocket. Phase-2 adds group **audio talk** to the same rooms. The room model is
n-way (any occupant may speak to all others), the server already owns per-room
state and metrics, and deployment is a single Go process. We needed a media
topology that scales beyond 2 participants, keeps the server able to observe/meter
media, and reuses the existing signaling channel.

## Decision

Implement a **server-side Selective Forwarding Unit (SFU)** built on Pion
WebRTC (`github.com/pion/webrtc/v4`), isolated in `internal/sfu/`. Each occupant
publishes **one Opus track** to the server; the SFU forwards it to the other
occupants of the same room (`internal/sfu/room.go`). Signaling
(`webrtc-offer`/`-answer`/`-ice`) reuses the existing `/ws` WebSocket and the one
`Envelope` type; audio **media** flows over WebRTC/SRTP (UDP), never through the
envelope.

## Alternatives considered

- **Full client mesh (P2P, no server media)** — each client connects directly to
  every other. Pros: no server media CPU/bandwidth; simplest server. Cons:
  O(n²) uplinks per client, poor scaling past ~3–4 speakers, no server-side
  metering/moderation of media, and encode cost multiplies on each client.
  Rejected: contradicts the "server owns room state and metrics" model and scales
  badly.
- **MCU (mixing unit)** — server decodes and mixes all audio into one stream.
  Pros: one downstream track per client; simplest client. Cons: high server CPU
  (decode+mix+encode), added latency, loses per-speaker control. Rejected as
  overkill for the current scale and unnecessary CPU.
- **Third-party/managed media SFU (e.g. LiveKit, Janus)** — Pros: batteries
  included. Cons: heavy new dependency/service, deployment complexity, and it
  duplicates the room model we already own. Rejected to keep the single-binary
  footprint.

## Consequences

- **Positive**: O(n) forwards, server can meter media
  (`chat_audio_publishers`, `chat_audio_packets_forwarded_total`), reuses the
  existing hub/room model and signaling channel, and keeps all WebRTC code behind
  a package boundary (depguard forbids `pion/webrtc` in `internal/domain`).
- **Negative / follow-ups**:
  - Adds the Pion dependency tree (large but intentional `go.sum`).
  - Introduces **server-initiated renegotiation** when a new publisher joins so
    existing peers receive the new track (see ADR-0002 area / `RoomSFU`).
  - Media is **single-pod** in-memory state — horizontal scaling of audio is a
    non-goal until a multi-pod SFU strategy exists.
  - Pion callbacks run on Pion goroutines and must bridge back through the hub's
    `cmds` channel to respect the single-writer / actor invariants.

## References

- `internal/sfu/api.go`, `internal/sfu/room.go`
- `docs/phase2-webrtc-sfu.md`
- `openspec/changes/webrtc-audio-pion/`

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
