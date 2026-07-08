## 0. Reference review

- [x] 0.1 Review sibling `webrtc-transcriber` for borrowable shape (offer/answer flow `internal/rtc/pion.go:44-62`, read-loop `:124-159`, FE signaling `frontend/src/composables/useWebRTC.ts:69-203`); it is `pion/webrtc/v2` record-only, so treat as reference only
- [x] 0.2 Re-derive the SFU media core from Pion v4 `examples/` (`sfu-minimal`, `broadcast`): `TrackLocalStaticRTP`, `RemoteTrack.Read`→`localTrack.Write`, `SettingEngine`/UDP mux, loopback tests

## 1. Dependencies and boundaries

- [x] 1.1 Add `github.com/pion/webrtc/v4` to `go.mod`; run `go mod tidy` and confirm an intentional `go.sum` diff
- [x] 1.2 Add `github.com/pion/webrtc` to the `domain` depguard deny-list in `.golangci.yml`
- [x] 1.3 `make build` and `make lint` pass with the new dependency

## 2. Protocol additions (Go)

- [x] 2.1 Add `omitempty` signaling fields to `Envelope` in `internal/transport/envelope.go`: `SDP`, `Candidate`, `SDPMid`, `SDPMLineIndex *uint16`, `Target`
- [x] 2.2 Add an additive audio-publishing signal (e.g. `Publishing bool` on `OccupantView`, and/or presence action `audio-on`/`audio-off`)
- [x] 2.3 Round-trip test: new fields marshal/unmarshal and are ignored by clients that omit them

## 3. SFU package (`internal/sfu/`)

- [x] 3.1 Create `internal/sfu/` with a shared `webrtc.API` builder (Opus MediaEngine, SettingEngine with `SetICEUDPMux`, ICE servers)
- [x] 3.2 Implement `roomSFU` with `peerState` keyed by occupant name (PeerConnection, published track, subscriptions)
- [x] 3.3 Handle an offer: create the peer connection, accept one inbound Opus track, produce an answer; expose server ICE candidates via callback
- [x] 3.4 Forward a publisher's track to every other peer in the room (fan-out), never echo to the sender, never cross rooms
- [x] 3.5 Add a new receiver's subscriptions to existing publishers when they join audio
- [x] 3.6 Teardown: close a peer connection, remove its track from other peers' subscriptions, release resources
- [x] 3.7 Unit tests (loopback peer connections, `-race`): answer negotiation, two-peer forwarding, no self-echo, teardown cleanup

## 4. Hub integration (`internal/transport/hub.go`)

- [x] 4.1 Add SFU state to the `hub` and construct it per room
- [x] 4.2 Add signaling command kinds (`cmdWebRTCOffer`, `cmdWebRTCAnswer`, `cmdWebRTCICE`) and any internal commands for bridged Pion callbacks
- [x] 4.3 Add a `deliverTo(name string, env Envelope)` helper (peer-targeted, reuses non-blocking `deliver`)
- [x] 4.4 Handle offer → SFU answer delivered to the originating occupant; relay ICE both directions; bridge Pion callbacks back through `h.cmds`
- [x] 4.5 Broadcast the additive audio-publishing signal on start/stop publishing
- [x] 4.6 Tear down the occupant's peer connection in `handleLeave`, `handleDisconnect`, and `handleKick` (idempotent)

## 5. Connection routing (`internal/transport/conn.go`)

- [x] 5.1 Replace the `not_implemented` stub for `webrtc-offer/answer/ice` with routing to the new hub commands
- [x] 5.2 Reject signaling before join with an `error` (code `not_joined`), connection stays open
- [x] 5.3 Ensure all signaling replies flow through the single `out`/`writeLoop` writer (no direct socket writes)

## 6. Server config and settings (`internal/transport/server.go`)

- [x] 6.1 Extend `Config`/`DefaultConfig` with ICE settings: `STUNURLs`, `TURNURLs` + credentials, `UDPMuxPort` (working local/LAN defaults)
- [x] 6.2 Build the shared `webrtc.API` in `NewServer` (keep the `NewServer` signature stable by adding to `Config`)
- [x] 6.3 Initialize the SFU in `getOrCreateHub`; release all peer connections in `removeHub`
- [x] 6.4 Expose ICE server list via `/api/settings` and the `ServerSettings` shape

## 7. Metrics (`internal/metrics/metrics.go`)

- [x] 7.1 Add gauges/counters: active audio publishers, forwarded tracks, negotiation success/failure
- [x] 7.2 Wire the collectors from the hub/SFU on publish, forward, and teardown

## 8. Transport integration tests (`internal/transport/`)

- [x] 8.1 Replace `TestWebRTCReservedType` with a negotiation test using a Pion peer as the test client (offer → answer → ICE → connected)
- [x] 8.2 Assert text/presence keep flowing during and after audio negotiation
- [x] 8.3 Assert peer-connection teardown on leave/disconnect/kick

## 9. Frontend protocol and signaling (`frontend/src`)

- [x] 9.1 Extend `protocol.ts`: add `webrtc-*` to `EnvType`, add SDP/candidate/target fields to `Envelope`, add the audio-publishing field to `OccupantView`, extend `ServerSettings` with ICE config
- [x] 9.2 In `useChat.ts`, add injectable `RTCPeerConnection` and `mediaDevices` factories (like `wsFactory`)
- [x] 9.3 Implement `joinAudio()`: getUserMedia → addTrack → createOffer → send `webrtc-offer`; handle `webrtc-answer` and `webrtc-ice`; `ontrack` exposes remote streams
- [x] 9.4 Implement client-side `muteAudio()` toggling `track.enabled` without renegotiation
- [x] 9.5 Build the peer connection from server-provided ICE config

## 10. Frontend UI (`frontend/src`)

- [x] 10.1 Add "Join Audio" and "Mute" controls to `ChatScreen.vue` quick menu; wire events in `App.vue`
- [x] 10.2 Render a per-occupant audio-publishing indicator near the presence dot
- [x] 10.3 Render `<audio autoplay>` elements for remote tracks (created after the join-audio user gesture)

## 11. Frontend tests

- [x] 11.1 Unit tests mocking `RTCPeerConnection` and `getUserMedia`: `joinAudio` sends an offer, applies the answer, adds ICE candidates
- [x] 11.2 Unit test: `muteAudio` toggles the local track and does not renegotiate
- [x] 11.3 Component test: audio controls render and emit the expected events; audio indicator reflects publishing state

## 12. Infrastructure

- [x] 12.1 Wire STUN/TURN and UDP mux port through env vars in `start.sh`; document `--tls` requirement for `getUserMedia`
- [x] 12.2 Expose the muxed UDP port in `deploy/docker-compose.yaml`
- [x] 12.3 Expose the UDP port in k8s `Service`/`Deployment`; document TURN and the single-pod SFU constraint in `deploy/README.md`

## 13. Documentation

- [x] 13.1 Update `docs/phase2-webrtc-sfu.md` to mark audio implemented, with config/infra notes
- [x] 13.2 Update `README.md` (audio feature + how to run with TLS/UDP) and `AGENTS.md` (audio no longer future; SFU/UDP/single-writer rules)

## 14. Verification

- [x] 14.1 Run `make verify` (build, vet, tidy-check, lint/depguard, `-race` tests, coverage floor) and fix issues
- [x] 14.2 Run `cd frontend && npm run verify`
- [x] 14.3 Run `make verify-all` (backend + frontend + E2E). NOTE: the "two occupants can talk over `./start.sh --tls`" step requires a real browser + microphone and must be verified manually by a human; automated coverage is provided by the Pion-client negotiation integration tests (`internal/transport/audio_test.go`) and the SFU loopback forwarding tests (`internal/sfu/room_test.go`).
