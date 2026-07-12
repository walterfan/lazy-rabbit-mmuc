## Context

The app runs a server-side Pion SFU (`internal/sfu/`) that forwards Opus audio between occupants of a room, signaled over the same WebSocket JSON `Envelope` protocol used for text chat (`internal/transport/`). The signaling is intentionally media-agnostic: `webrtc-offer` / `webrtc-answer` / `webrtc-ice` envelopes carry any SDP/ICE, and each occupant already has (at most) one server peer connection. Today the SFU registers only Opus and forwards a single per-peer local track. Publishing state is tracked only in the transport hub (`hub.publishing`), never in `domain` (enforced by depguard). The frontend WebRTC client lives in `useChat.ts`, with left-nav audio controls in `ChatScreen.vue`.

Video was anticipated from the start ("WebRTC audio/video transport" in the original design), so the WebSocket layer needs the least work; the effort concentrates in codec registration and dual-track forwarding in the SFU, plus frontend UI/media wiring.

## Goals / Non-Goals

**Goals:**
- Occupants can start/stop publishing camera video; the SFU forwards it to all other occupants.
- Left-nav "Start Video" / "Stop Video" controls mirroring the audio Join/Mute controls.
- Remote video rendering plus a local self-view; a per-occupant video indicator.
- `video-on` / `video-off` presence signaling and video Prometheus metrics.
- Keep `domain` media-free; keep the single-writer / hub-owns-state concurrency model.

**Non-Goals:**
- Screen sharing, simulcast, or SVC.
- Bandwidth adaptation, active-speaker layout, or grid/gallery view logic beyond simple rendering.
- Recording, transcription, or server-side transcoding.
- Changing the WebSocket envelope shape (no new signaling types).

## Decisions

### 1. Reuse the single per-occupant peer connection for both audio and video
Add the video track to the existing `RTCPeerConnection` and renegotiate, rather than opening a second connection.
- **Why:** matches browser behavior, reuses the working `webrtc-offer/answer/ice` renegotiation path (`room.go` `renegotiate` / frontend `handleRenegotiation`), avoids duplicating ICE routing and connection lifecycle.
- **Alternative considered:** a dedicated video peer connection per occupant — rejected as it doubles signaling state and complicates teardown for little benefit at this scale.
- **Consequence:** an occupant may start video before audio; the SFU must create/keep a peer connection when the first track (audio *or* video) is published, and route incoming tracks by `remote.Kind()`.

### 2. Register VP8 for video
Register `webrtc.MimeTypeVP8` (`RTPCodecTypeVideo`, payload 96) in the MediaEngine with NACK + PLI RTCP feedback, and add a PLI-generator interceptor so late subscribers get a keyframe.
- **Why:** VP8 is universally supported by browsers and Pion, needs no licensing, and is the simplest reliable choice for an SFU.
- **Alternative considered:** H264 — better hardware support but codec-negotiation and payload-type quirks; VP8 is lower friction for a first version.

### 3. Dual local tracks per peer, routed by kind
Extend `peerState` with a second `TrackLocalStaticRTP` for video (id `"video"`). In `OnTrack`, dispatch by `remote.Kind()` into the matching local track's `pump`; in the cross-subscribe fan-out, `AddTrack` both local tracks. Add an `OnTrackPublished(occupant, kind)` SFU callback so the hub learns audio-vs-video granularity (current `OnConnected/OnClosed` are per-connection).
- **Why:** minimal change to the proven forwarding loop; keeps audio and video independent while sharing one connection.
- **Alternative considered:** generalize `local` into a `map[RTPCodecType]*TrackLocalStaticRTP` — cleaner long-term but a larger refactor; a named `localVideo` field keeps the diff small and reviewable.

### 4. Track video-publishing state in the hub, not domain
Add `hub.publishingVideo map[string]bool`, `PresenceVideoOn/Off`, and `OccupantView.PublishingVideo`, mirroring the audio handlers. `domain` stays untouched.
- **Why:** preserves the depguard boundary and the existing separation where all media state lives in transport.

### 5. Gate with a separate `videoEnabled` setting
Expose `videoEnabled` in `/api/settings` (true when ICE is configured), independent of `audioEnabled`, so operators can enable audio-only deployments.

## Risks / Trade-offs

- **Bandwidth: video fan-out is O(n²) per room** → Keep rooms small for now; document the limit. Simulcast/adaptation is a future non-goal.
- **Keyframe delay for late subscribers** → Mitigate with the PLI-generator interceptor so a keyframe is requested when a new subscriber attaches.
- **Renegotiation races on the shared peer connection (audio+video started close together)** → Serialize negotiation through the existing hub goroutine and the single-offer-per-occupant rule already enforced in `handleOfferLocked`; Pion callbacks bridge onto the hub via `h.cmds`, never touching the socket directly.
- **Camera permission denied / no device** → Frontend surfaces an error and leaves video inactive without breaking audio or text.
- **1500-byte RTP read buffer** → Adequate for MTU-sized VP8 packets; unchanged.
- **Rollback** → The feature is additive and gated by `videoEnabled`; disabling the setting (or ICE) hides the controls and prevents video negotiation without affecting audio/text.

## Open Questions

- Should the per-occupant self-view be always-on when publishing, or a toggle? (Default: always-on while publishing.)
- Do we distinguish "camera muted" (track disabled, still negotiated) from "stopped" (track removed)? Initial version: Stop fully releases the camera; a separate mute is out of scope.
- Should audio metrics be generalized to media-neutral `chat_webrtc_negotiations_total` instead of adding parallel video counters? Deferred; initial version adds parallel video counters.
