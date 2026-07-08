## Why

Audio talk is the documented Phase-2 feature (`docs/phase2-webrtc-sfu.md`, `AGENTS.md`, `README.md`): the WebSocket protocol already reserves `webrtc-offer`/`webrtc-answer`/`webrtc-ice` types that today return an `error` with code `not_implemented`. This change implements real-time audio so occupants of a room can talk, reusing the existing signaling channel and room model rather than building a parallel system.

## What Changes

- Implement a server-side **SFU on Pion** (`github.com/pion/webrtc/v4`): each occupant publishes one Opus mic track and the server selectively forwards it to the other occupants of the same room. One `RTCPeerConnection` per occupant, negotiated with the server.
- Replace the `not_implemented` stub for the reserved `webrtc-*` envelope types with real signaling routed through the per-room hub; signaling (offer/answer/ICE) stays on the existing `/ws` WebSocket. Text media never moves to a DataChannel.
- **Extend the protocol** (additive, backward-compatible): add SDP/ICE-candidate fields to the single `Envelope`; add `webrtc-*` type constants to the frontend; add an audio-publishing signal so clients can show who is on audio. **BREAKING**: none — all fields are `omitempty` and older clients ignore them; unknown types still return an `error` without dropping the connection.
- Frontend: a "Join Audio" control that captures the mic via `getUserMedia`, opens an `RTCPeerConnection`, and drives negotiation through `useChat`; a client-side "Mute" toggle; remote-audio playback; per-occupant audio indicators.
- Access model: **any occupant may join audio**; mute is client-side. No host gating in this change.
- **Connectivity/infra (full scope)**: configurable STUN and TURN servers, a single muxed UDP port for SRTP via Pion `SetICEUDPMux`, and updates to `start.sh`/`deploy/` (docker + k8s) to expose that UDP port and document TURN and the single-pod SFU constraint.
- Metrics: gauges/counters for active audio publishers, forwarded tracks, and negotiation outcomes.

## Capabilities

### New Capabilities
- `webrtc-audio`: Real-time room audio via a Pion SFU — mic publish, server-side selective forwarding to co-occupants, offer/answer/ICE signaling over the existing WebSocket, client-side mute, and peer-connection teardown on leave/disconnect/kick.

### Modified Capabilities
<!-- The realtime-signaling extensibility requirement lives in the text-chat-muc change (not yet archived into openspec/specs/), so there is no canonical spec file to delta here. The new webrtc-audio spec supersedes the "reserved/not_implemented" behavior; the graceful-error-on-unknown-type guarantee is preserved. -->

## Impact

- **Dependencies**: add `github.com/pion/webrtc/v4` and its `pion/*` transitive tree (large but intentional `go.sum` diff); `go mod tidy`. Optionally add `pion/webrtc` to the `domain` depguard deny-list to protect the boundary.
- **New package** `internal/sfu/`: all Pion/WebRTC media code (peer connections, track forwarding, ICE). Keeps `internal/transport` thin and `internal/domain` pure.
- **Transport** (`internal/transport/`): `envelope.go` (new fields), `conn.go` (route `webrtc-*` instead of stubbing), `hub.go` (SFU state, new command kinds, `deliverTo`, teardown on leave/disconnect/kick), `server.go` (`Config` ICE settings, shared `webrtc.API`, SFU init/cleanup, `/api/settings` exposes ICE config).
- **Metrics** (`internal/metrics/`): new audio collectors.
- **Frontend** (`frontend/src/`): `protocol.ts`, `composables/useChat.ts` (RTCPeerConnection + getUserMedia + signaling), `components/ChatScreen.vue` and `App.vue` (audio controls, indicators, remote `<audio>`).
- **Infra**: `start.sh`, `generate-certs.sh` (secure context already works over `--tls`), `deploy/docker-compose.yaml`, `deploy/k8s/*`, `deploy/README.md` (UDP exposure, STUN/TURN, single-pod note).
- **Docs**: `docs/phase2-webrtc-sfu.md` (mark implemented), `README.md`, `AGENTS.md`.
