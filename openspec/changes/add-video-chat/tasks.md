## 1. SFU: video codec and dual-track forwarding

- [x] 1.1 In `internal/sfu/api.go`, register `webrtc.MimeTypeVP8` (payload 96, `RTPCodecTypeVideo`) in the MediaEngine with NACK + PLI RTCP feedback
- [x] 1.2 Add a PLI-generator interceptor to the interceptor registry so late subscribers receive a keyframe
- [x] 1.3 In `internal/sfu/room.go`, extend `peerState` with a second `localVideo *webrtc.TrackLocalStaticRTP` (id `"video"`, stream `"sfu-"+occupant`)
- [x] 1.4 In `handleOfferLocked`, create the video local track and add both audio and video local tracks in the cross-subscribe fan-out loops
- [x] 1.5 Route `OnTrack` by `remote.Kind()` into the matching local track's `pump` (audio→audio, video→video)
- [x] 1.6 Add an `OnTrackPublished(occupant, kind)` callback to `Callbacks` and fire it (bridged to the hub) when a remote track begins forwarding
- [x] 1.7 Ensure `Close`/`CloseAll` tear down both tracks and stop both pumps cleanly (verify no goroutine leak under `-race`)

## 2. Transport: presence, state, and settings

- [x] 2.1 In `internal/transport/envelope.go`, add `PresenceVideoOn = "video-on"` / `PresenceVideoOff = "video-off"` and `OccupantView.PublishingVideo bool`
- [x] 2.2 In `internal/transport/hub.go`, add `publishingVideo map[string]bool` and reflect it into `OccupantView.PublishingVideo` in `occupantViews`
- [x] 2.3 Add internal cmd kinds (`cmdVideoStarted`/`cmdVideoStopped`) and handlers that set/clear state and broadcast `PresenceVideoOn`/`PresenceVideoOff`
- [x] 2.4 Wire the SFU `OnTrackPublished(occupant, kind)` callback to post the video started/stopped commands via `h.post` (never touch socket/state from the Pion goroutine)
- [x] 2.5 Extend `teardownAudio` (or add `teardownVideo`) so leave/disconnect/kick clears video publishing and broadcasts `video-off`
- [x] 2.6 In `internal/transport/server.go`, expose `videoEnabled` in `handleSettings` (true when ICE is configured)

## 3. Metrics

- [x] 3.1 In `internal/metrics/metrics.go`, add `VideoPublishers` gauge (`chat_video_publishers`) and `VideoForwarded` counter (`chat_video_packets_forwarded_total`)
- [x] 3.2 Increment/decrement `VideoPublishers` in the video started/stopped hub handlers; increment `VideoForwarded` on video RTP forward

## 4. Frontend protocol and state

- [x] 4.1 In `frontend/src/protocol.ts`, add `VideoOn: 'video-on'` / `VideoOff: 'video-off'` to `PresenceAction`, `videoEnabled?: boolean` to `ServerSettings`, and `publishingVideo?: boolean` to `OccupantView`
- [x] 4.2 In `frontend/src/composables/useChat.ts`, add refs `videoActive`, `remoteVideoStreams` and export them
- [x] 4.3 Implement `joinVideo()`: `getUserMedia({ video: true })`, add the video track to the existing peer connection, renegotiate via the existing offer path, set `videoActive`
- [x] 4.4 Implement `stopVideo()`: stop/release the camera track, cease forwarding, reset `videoActive`; wire into leave/kick/socket-close cleanup paths
- [x] 4.5 Route `pc.ontrack` by `ev.track.kind`: video tracks into `remoteVideoStreams`, audio into `remoteStreams`
- [x] 4.6 Handle `VideoOn`/`VideoOff` presence in `handle()` (update publishing flag + notice)

## 5. Frontend UI

- [x] 5.1 In `frontend/src/components/ChatScreen.vue`, add left-nav "Start Video" (when `!videoActive`) and "Stop Video" (when `videoActive`) buttons emitting `videoJoin`/`videoStop`, gated by a `videoEnabled` prop
- [x] 5.2 Add remote `<video autoplay playsinline>` elements for each `remoteVideoStreams` entry, using `attachStream()`
- [x] 5.3 Add a muted local self-view `<video>` shown while `videoActive`
- [x] 5.4 Add a video publishing indicator (e.g. `📹`) next to occupants with `publishingVideo`
- [x] 5.5 In `frontend/src/App.vue`, add a `videoEnabled` computed and wire video props/handlers (`@video-join="chat.joinVideo"`, `@video-stop`, `:video-active`, `:remote-video-streams`, `:video-enabled`) to `ChatScreen`

## 6. Tests and verification

- [x] 6.1 Backend: add SFU tests for VP8 registration and video track forwarding (routing by kind); run under `-race`
- [x] 6.2 Backend: add hub tests for `video-on`/`video-off` broadcast, `PublishingVideo` in occupant views, and teardown on leave/kick/disconnect
- [x] 6.3 Frontend: add `useChat.test.ts` cases for `joinVideo`/`stopVideo` (with `getVideoTracks` mocks) and video track routing
- [x] 6.4 Frontend: add `components.test.ts` cases for Start/Stop Video control visibility and emitted events
- [x] 6.5 Extend/verify E2E flow to cover two occupants exchanging video
- [x] 6.6 Run `make verify` (backend) and `cd frontend && npm run verify` (frontend); report results
