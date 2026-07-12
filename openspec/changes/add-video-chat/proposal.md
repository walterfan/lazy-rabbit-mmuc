## Why

The app already supports real-time text chat and audio talk over a server-side Pion SFU, but occupants cannot share live video. Video presence is the natural next step for a multi-user chat room and the WebSocket signaling protocol was already designed to be media-neutral (the same `webrtc-*` envelopes carry any SDP/ICE), so the incremental cost is low.

## What Changes

- Add live video publishing/subscribing to rooms via the existing Pion SFU, forwarded between occupants like audio.
- Add left-nav "Start Video" / "Stop Video" controls to the chat screen (mirroring the existing audio Join/Mute controls).
- Render remote occupants' video in the chat screen and show a local self-view for the publisher.
- Register a video codec (VP8) in the SFU MediaEngine and forward video RTP on a second per-peer local track, routing incoming tracks by kind.
- Add `video-on` / `video-off` presence actions and a per-occupant video-publishing indicator in the occupant list.
- Add video Prometheus metrics (publishers, packets forwarded) alongside the audio collectors.
- Gate the feature behind a server setting (`videoEnabled`) so it can be disabled when ICE is not configured.
- No new WebSocket envelope types are required: video negotiates over the same `webrtc-offer` / `webrtc-answer` / `webrtc-ice` envelopes on the existing per-occupant peer connection.

## Capabilities

### New Capabilities
- `video-chat`: Occupants can start and stop publishing their camera video in a room; the SFU forwards each publisher's video to all other occupants, who see remote video and a live publishing indicator. Includes the left-nav Start/Stop Video controls, `video-on`/`video-off` presence signaling, and video metrics.

### Modified Capabilities
<!-- No existing specs; nothing to modify. -->

## Impact

- **Backend**
  - `internal/sfu/api.go`: register VP8 (`RTPCodecTypeVideo`) with RTCP feedback (NACK/PLI) in the MediaEngine.
  - `internal/sfu/room.go`: add a per-peer video local track, route `OnTrack` by `remote.Kind()`, add video to the cross-subscribe fan-out; optionally add an `OnTrackPublished(occupant, kind)` callback so the hub can distinguish audio vs. video publishing.
  - `internal/transport/envelope.go`: add `PresenceVideoOn`/`PresenceVideoOff` and `OccupantView.PublishingVideo`.
  - `internal/transport/hub.go`: track video-publishing state and broadcast video presence; wire video metrics.
  - `internal/transport/server.go`: expose `videoEnabled` in `/api/settings`.
  - `internal/metrics/metrics.go`: add `VideoPublishers` gauge and `VideoForwarded` counter.
  - `internal/domain/`: **no changes** (must stay media-free per depguard boundary).
- **Frontend**
  - `frontend/src/protocol.ts`: add `VideoOn`/`VideoOff` presence actions, `videoEnabled` setting, `publishingVideo` occupant flag.
  - `frontend/src/composables/useChat.ts`: `joinVideo()`/`stopVideo()`, add video track to the existing peer connection with renegotiation, route remote video tracks by kind.
  - `frontend/src/components/ChatScreen.vue`: left-nav Start/Stop Video buttons, remote `<video>` elements, local self-view, video publishing indicator.
  - `frontend/src/App.vue`: `videoEnabled` computed and video prop/handler wiring.
- **Dependencies**: none new (Pion already supports VP8).
- **Tests**: unit tests for `joinVideo`/`stopVideo` and video controls; existing E2E audio flows extended for video.
