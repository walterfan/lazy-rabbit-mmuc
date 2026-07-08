# Phase 2 — Audio via WebRTC (Pion SFU)

**Status: implemented.** Audio talk is delivered by a server-side SFU built on
`github.com/pion/webrtc/v4`. Occupants publish one Opus mic track and the server
forwards it to the other occupants of the room. Signaling reuses the existing
`/ws` WebSocket via the `webrtc-offer` / `webrtc-answer` / `webrtc-ice` envelope
types. This document records the design and how to run it.

## How to run

- Serve over TLS so the browser allows microphone capture: `./start.sh --tls`.
- Configure ICE/UDP via env vars (see `deploy/README.md`):
  `STUN_URLS`, `TURN_URLS` + `TURN_USERNAME`/`TURN_CREDENTIAL`, `UDP_MUX_PORT`.
- Click **Join Audio** in the room; **Mute** toggles the mic locally.
- Media flows over the single muxed UDP port (`UDP_MUX_PORT`); expose it in
  docker/k8s and configure TURN for symmetric NAT.

## Implementation map

- SFU media core: `internal/sfu/` (`api.go` shared `webrtc.API` + Opus
  MediaEngine + `SetICEUDPMux`; `room.go` per-occupant peer connections, RTP
  fan-out, server-initiated renegotiation, teardown).
- Signaling routing + peer-targeted delivery: `internal/transport/hub.go`
  (`cmdWebRTC*` + bridged Pion callbacks via `h.cmds`, `deliverTo`) and
  `internal/transport/conn.go` (routes `webrtc-*`, rejects pre-join with
  `not_joined`).
- Config + ICE exposure: `internal/transport/server.go` (`ICEConfig`,
  `/api/settings` `iceServers`), env wiring in `cmd/server/main.go`.
- Frontend: `frontend/src/composables/useChat.ts` (RTCPeerConnection,
  getUserMedia, offer/answer/ICE, mute) and `components/ChatScreen.vue`
  (Join Audio / Mute controls, audio indicator, remote `<audio>` playback).
- Metrics: `chat_audio_publishers`, `chat_audio_packets_forwarded_total`,
  `chat_audio_negotiations_total`.

---

## Original plan (retained for context)

## Transport recap
- Text and control stay on the **WebSocket** (JSON `Envelope`) permanently.
  Text is never moved to a WebRTC DataChannel — the server must keep ownership
  of sequence numbers, ordering, presence, and metrics.
- Audio media will flow over **WebRTC / SRTP** to a server-side **SFU** built on
  [Pion](https://github.com/pion/webrtc). Each client publishes one audio track
  to the SFU, which selectively forwards it to the other occupants of the room.

## Signaling reuse
Signaling (offer / answer / ICE) is carried over the **same WebSocket** using
reserved envelope types, already wired to fail gracefully today:

- `webrtc-offer`, `webrtc-answer`, `webrtc-ice`

Currently the server replies to these with an `error` envelope
(`code: "not_implemented"`) **without dropping the connection** — verified by
`TestWebRTCReservedType` and the extensibility spec. A future change replaces
that stub with real SFU negotiation.

## Groundwork in place
- `Envelope` has room/nick fields plus a `body` that can carry SDP/ICE payloads;
  extend with dedicated fields when implementing.
- The per-room hub (`internal/transport/hub.go`) already owns per-room occupant
  state; the SFU's per-room peer-connection set maps onto the same hub.
- `pion/webrtc` is intentionally **not** yet a dependency (keeps `go.mod` lean);
  add it in the audio change.

## Sketch of the audio change
1. Add `pion/webrtc` and an SFU per room (tracks keyed by occupant).
2. Handle `webrtc-offer` → create/attach a `PeerConnection`, publish the
   client's audio track to the room SFU, answer with `webrtc-answer`.
3. Relay `webrtc-ice` both directions.
4. On occupant leave/disconnect, tear down the peer connection and tracks.
5. Frontend: add a "join audio" control that opens a `RTCPeerConnection`,
   captures the mic, and drives the signaling through `useChat`.
6. Metrics: add gauges/counters for active audio publishers and forwarded
   tracks (extend the MDD targets).
