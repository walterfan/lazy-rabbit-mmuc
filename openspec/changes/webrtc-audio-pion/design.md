## Context

The chat is a Go + Gin backend with a per-room actor hub and a Vue 3 frontend, communicating over a single WebSocket `Envelope` JSON protocol. Room state is owned by a single hub goroutine (`internal/transport/hub.go`); connection goroutines talk to it only through the `cmds` channel, and all socket writes go through one writer goroutine per connection (`writeLoop`, gorilla/websocket forbids concurrent writes).

Phase-2 audio is documented and pre-wired:
- `internal/transport/envelope.go:21-24` reserves `webrtc-offer`/`webrtc-answer`/`webrtc-ice`.
- `internal/transport/conn.go:168-171` currently answers those with an `error` (`code: not_implemented`) without dropping the connection; `TestWebRTCReservedType` (`internal/transport/integration_test.go:204-223`) verifies this.
- `docs/phase2-webrtc-sfu.md` commits to a **server-side SFU on Pion**, signaling reused on `/ws`, text never on a DataChannel.
- `Occupant` already has `Presence` (`internal/domain/domain.go`); the domain has no media state and must stay pure (depguard denies `gin`/`net/http`/`gorilla` in `internal/domain/**`, `.golangci.yml:20-32`).
- TLS/WSS already works via `./start.sh --tls` + `generate-certs.sh` (secure context for `getUserMedia`). Deploy currently exposes only TCP :8080.

Decisions confirmed with the stakeholder: **Pion SFU**; **full infra** (STUN + TURN, muxed UDP, docker/k8s exposure); **Go + frontend unit/integration tests, no brittle audio E2E**; **all occupants may join audio, mute is client-side**.

## Goals / Non-Goals

**Goals:**
- Occupants of a room can publish one Opus mic track and hear all other publishers, via a server-side Pion SFU.
- Reuse the existing `/ws` WebSocket and reserved `webrtc-*` types for signaling; keep text/presence/ordering/metrics unchanged.
- Keep all WebRTC/Pion code out of `internal/domain`; keep the actor model and single-writer invariants.
- Configuration-driven ICE (STUN/TURN) and a single muxed UDP media port; expose ICE config to the browser.
- Additive, backward-compatible protocol; unknown types still return `error` without dropping the connection.

**Non-Goals:**
- Video, screen share, or recording.
- Host-gated audio or server-enforced mute/moderation of audio (mute is client-side only).
- Multi-pod / horizontally scaled SFU (single-pod, in-memory state remains, consistent with current deployment).
- Simulcast, bandwidth estimation tuning, or advanced audio processing beyond Opus defaults.
- Real-mic Playwright E2E (covered by Go + FE unit/integration instead).
- Moving text to a WebRTC DataChannel.

## Decisions

### D1: Server-side SFU on Pion, new package `internal/sfu/`
All Pion code lives in a new `internal/sfu/` package: a `roomSFU` holding a `map[string]*peerState` keyed by occupant name, where `peerState` owns the `*webrtc.PeerConnection`, the occupant's inbound (published) track, and the set of outbound `*webrtc.TrackLocalStaticRTP` subscriptions to other occupants. A single shared `*webrtc.API` (MediaEngine = Opus, SettingEngine = UDP mux + ICE servers) is built once in `NewServer`.
- **Why:** SFU scales O(n) forwards vs mesh O(n²), lets the server meter media, and matches `docs/phase2-webrtc-sfu.md`. A dedicated package keeps `internal/transport` thin and lets depguard forbid Pion in `internal/domain`.
- **Alternatives:** client mesh (rejected — diverges from docs, no server metering, O(n²)); embedding Pion directly in `transport` (rejected — muddies the package boundary).

### D2: Signaling routed through the hub; peer-targeted delivery
`conn.go` stops stubbing `webrtc-*` and instead sends new hub commands (`cmdWebRTCOffer`, `cmdWebRTCAnswer`, `cmdWebRTCICE`). The hub calls `internal/sfu` on its own goroutine and routes replies (answer, server ICE) back to the originating occupant via a new `deliverTo(name string, env Envelope)` helper wrapping the existing non-blocking `deliver`. Signaling is 1:1 (client ↔ server SFU), never broadcast.
- **Why:** Preserves the "read loop → command → hub mutates → single writer emits" pattern (AGENTS.md). `deliver` already sends to one client with backpressure drop; `deliverTo` is a thin named wrapper.
- **Alternatives:** returning the answer synchronously in `hubReply` (works for the answer but not for async server ICE trickle, so async delivery via `send`/`out` is used uniformly).

### D3: Bridging Pion callback goroutines back into the hub
Pion invokes `OnICECandidate`, `OnTrack`, `OnConnectionStateChange` on its own goroutines. These callbacks MUST NOT touch the socket or hub maps directly. Instead each callback posts a `hubCmd` onto `h.cmds` (e.g. a `cmdWebRTCICE` carrying a server-generated candidate, or an internal `cmdAudioTrack`/`cmdPeerState` command). The hub goroutine then performs the map mutation and calls `deliverTo` (which enqueues onto the target's `out`).
- **Why:** Satisfies "connection goroutines communicate via channels only" and "all socket writes go through the one writer goroutine"; keeps everything `-race` clean.
- **Trade-off:** A little extra channel plumbing, but it is the only safe pattern given Pion's threading model.

### D4: Protocol additions (additive, Go + TS in lockstep)
Extend `Envelope` (`envelope.go`) with `omitempty` fields: `SDP string` (offer/answer), `Candidate string`, `SDPMid string`, `SDPMLineIndex *uint16` (ICE), and reuse `Nick`/add `Target string` for addressing. Add an audio-publishing signal — a `publishing bool` on `OccupantView` and/or a presence `action: audio-on`/`audio-off` — additive so older clients ignore it. Mirror all of this in `frontend/src/protocol.ts` and add `webrtc-*` to `EnvType`.
- **Why:** One `Envelope` type is the project invariant; `omitempty` keeps older clients working; the graceful-error-on-unknown-type guarantee is preserved.

### D4b: Server-initiated renegotiation on peer-set changes
When a new occupant starts publishing, their forwarding track must be added to every existing peer's connection. Adding a track to an already-established `PeerConnection` requires renegotiation. The SFU therefore, after mutating tracks, creates a fresh offer for each affected existing peer and emits it via an `OnRenegotiate(occupant, offerSDP)` callback; the hub delivers it as a `webrtc-offer` addressed to that occupant, and the client answers with `webrtc-answer` routed back through a new `HandleAnswer(occupant, sdp)` SFU method. The initial publish still uses the client-initiated offer→answer path.
- **Why:** Standard SFU pattern; without it, occupants who joined audio earlier never hear later joiners (verified by the loopback test). Renegotiation offers reuse the same reserved `webrtc-offer`/`webrtc-answer` envelope types, so no new protocol surface.
- **Alternatives:** pre-adding a fixed pool of recvonly transceivers (rejected — caps publishers, still needs renegotiation for track binding).

### D5: Peer-connection lifecycle tied to occupant lifecycle
Teardown hooks are added to `handleLeave`, `handleDisconnect`, and `handleKick` in `hub.go`, and final release in `server.go removeHub`. Closing a `peerState` closes its `PeerConnection`, removes its published track from every other peer's subscription set, and updates metrics.
- **Why:** The per-room PeerConnection set maps 1:1 onto `hub.clients` (docs `:28-29`); reusing the existing three exit paths guarantees no leaked peer connections.

### D6: ICE / UDP transport configuration
`Config` (`server.go`) gains ICE settings: `STUNURLs []string`, `TURNURLs []string` + credentials, and `UDPMuxPort int`. `SettingEngine.SetICEUDPMux` binds one UDP port for all peer connections. `/api/settings` (and `ServerSettings` on the frontend) surface the ICE server list so the browser builds `new RTCPeerConnection({ iceServers })`. Defaults: a public/loopback STUN default and mux port suitable for local/LAN; TURN empty unless configured.
- **Why:** Single muxed UDP port is far simpler to expose in docker/k8s than a range; STUN handles reflexive NAT, TURN handles symmetric NAT.
- **Alternatives:** ephemeral UDP port range (rejected — harder to expose/firewall).

### D7: Frontend audio via injectable factories
`useChat.ts` manages one `RTCPeerConnection`: `joinAudio()` calls `getUserMedia({audio:true})`, adds the track, `createOffer`, sends `webrtc-offer`; handles `webrtc-answer` (`setRemoteDescription`) and `webrtc-ice` (`addIceCandidate`); `ontrack` attaches remote streams for `<audio autoplay>`. `muteAudio()` toggles `track.enabled` (no renegotiation). `RTCPeerConnection` and `navigator.mediaDevices` are obtained through injectable factories (like the existing `wsFactory`) so unit tests can mock them.
- **Why:** Keeps the composable as the single protocol-isolation layer (design intent) and makes signaling logic unit-testable without a real browser/mic.

### D8: Testing — Go + frontend unit/integration, no audio E2E
Replace `TestWebRTCReservedType` with a negotiation integration test that uses a **Pion peer as the test client** (offer → assert `webrtc-answer` → exchange ICE → assert connected; assert text still flows). Add `internal/sfu` unit tests using loopback peer connections to verify forwarding fan-out and teardown, all under `-race`. Frontend Vitest mocks `RTCPeerConnection` + `getUserMedia` to assert the offer/answer/ICE/mute flow. Optionally add an envelope-level `audio.feature` BDD scenario.
- **Why:** Real-mic Playwright is flaky and needs fake-media flags; Pion-as-client + mocks give deterministic, race-clean coverage that counts toward the 70% floor.

## Risks / Trade-offs

- **[Pion callback goroutines vs. single-writer / hub ownership]** → All callbacks hand off via `h.cmds`; all socket writes go through `out`/`writeLoop`. Enforced by code review and `-race` tests.
- **[Large `go.mod`/`go.sum` diff from the pion/* tree]** → Justified by the audio phase; run `go mod tidy`; the `tidy-check` gate keeps it intentional. Add `pion/webrtc` to the domain deny-list to prevent boundary erosion.
- **[NAT traversal failures]** → STUN for reflexive NAT; configurable TURN for symmetric NAT; document that without TURN, some networks won't connect.
- **[Single-pod SFU / in-memory state]** → Documented constraint (matches current deployment); horizontal scaling is a non-goal. UDP mux port must route to the one pod.
- **[Browser autoplay policy blocks remote audio]** → The "Join Audio" user gesture unlocks playback; remote `<audio>` created after that gesture.
- **[Coverage floor (70%) on new transport/SFU code]** → Loopback unit tests and the Pion-client integration test keep coverage green.
- **[Protocol drift Go↔TS]** → Add fields in the same change; keep JSON tags identical; a round-trip test guards the new fields.
- **[Kick force-closes socket then disconnect path runs]** → Teardown is idempotent (closing an already-removed peer is a no-op), matching the existing guarded `handleDisconnect`.

## Migration Plan

- Purely additive protocol and a new optional capability; no data migration (in-memory). Deploy backend + frontend together for the full UX. An old frontend against the new backend simply never sends `webrtc-*` (no audio, text unchanged); a new frontend against an old backend receives `not_implemented` and disables the audio button gracefully.
- Infra: expose the configured UDP mux port in docker-compose and k8s; set STUN/TURN env vars. Running over `./start.sh --tls` is required for `getUserMedia` (already supported).
- **Rollback:** revert the change; the reserved types return to `not_implemented`; no persisted state to unwind. Remove the exposed UDP port from deploy manifests.

## Open Questions

- TURN credentials management: static long-term credentials via env vars for this change, or time-limited REST credentials? Default: static env-var credentials; REST/ephemeral credentials can be a follow-up.
- Audio-publishing signal shape: a `publishing` boolean on `OccupantView` vs. a dedicated presence `action`. Default: add `publishing` to `OccupantView` (roster/presence carry it) unless review prefers a separate action.
- Should a max-publishers-per-room limit be enforced now? Default: no hard limit in this change (document as a scaling consideration), add a `Config` knob only if needed.

## Reference implementation: `webrtc-transcriber`

A sibling project (`/Users/walterfan/workspace/walter/webrtc-transcriber`) uses Pion, so it was reviewed for reuse. **Verdict: reference for shape only, not copy-paste.** It is a **record-only / recv-only app on the ancient `pion/webrtc/v2` (2019)**: no custom `MediaEngine`/`SettingEngine`/interceptor `Registry`, no UDP mux, no outbound `TrackLocalStaticRTP`, no SFU forwarding, non-trickle single-HTTP-POST signaling, STUN-only (no TURN), no TLS, and zero tests. We target modern **`pion/webrtc/v4`**, so borrow patterns and re-derive the media core from Pion v4 `examples/` (`sfu-minimal`, `broadcast`).

**Borrow (adapt to v4):**
- Offer→answer sequence — `internal/rtc/pion.go:44-62` (`ProcessOffer`): `SetRemoteDescription → CreateAnswer → SetLocalDescription`. We add `GatheringCompletePromise` or trickle.
- Service/PeerConnection interface seam — `internal/rtc/service.go:14-23`: clean abstraction to wrap per-room peer connections.
- Inbound RTP read-loop skeleton — `internal/rtc/pion.go:124-159` (`for { track.ReadRTP() ... }` with ctx cancel + EOF). **Replace the payload sink at `pion.go:146` with `outTrack.WriteRTP(packet)` fan-out** — that line is the clean seam where transcription ends and SFU forwarding begins.
- Browser signaling state machine — `frontend/src/composables/useWebRTC.ts:69-203` (`getUserMedia` → `addTrack` → `createOffer` → send → `setRemoteDescription`) and the `getStats` codec/transport diagnostics (`:141-167`). **Add `pc.ontrack`** (that app never receives audio) and switch to trickle over our `/ws`.

**Do NOT reuse:** the shared-var track/DataChannel readiness race (`pion.go:255-278`) — our hub owns state in one goroutine and callbacks post to `h.cmds` instead; the never-called `Close()` teardown pattern (leak-prone); Opus decode/PCM/WAV and all `internal/transcribe/*` (an SFU forwards RTP, never decodes); vendor selection, file endpoints, auth store, `env.example`.

**Must build ourselves (the sibling has no example):** custom `webrtc.NewAPI` + `MediaEngine` with explicit Opus `RTPCodecCapability`; `SettingEngine.SetICEUDPMux` (single muxed UDP port); `pion/interceptor` registry; outbound `TrackLocalStaticRTP` + `WriteRTP` fan-out (the SFU core); TURN/ICE-from-config; renegotiation on new subscriber tracks; PeerConnection teardown on disconnect; and a Pion loopback test harness.
