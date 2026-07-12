## ADDED Requirements

### Requirement: Start video publishing

The system SHALL allow a joined occupant to start publishing their camera video into the room, using the existing per-occupant WebRTC peer connection and the media-neutral `webrtc-offer` / `webrtc-answer` / `webrtc-ice` signaling envelopes. The SFU SHALL forward the publisher's video track to all other occupants in the room. Video publishing SHALL only be available when the server reports the feature as enabled.

#### Scenario: Occupant starts video

- **WHEN** a joined occupant activates the "Start Video" control and grants camera access
- **THEN** the client acquires a camera video track, adds it to the existing peer connection, renegotiates, and the SFU begins forwarding that video to all other occupants in the room

#### Scenario: Video disabled by server

- **WHEN** the server reports video is not enabled (e.g. ICE not configured)
- **THEN** the "Start Video" control is not shown and no video negotiation is attempted

#### Scenario: Not joined

- **WHEN** a client that has not joined a room sends a video negotiation envelope
- **THEN** the server responds with a not-joined error envelope and does not drop the connection

### Requirement: Stop video publishing

The system SHALL allow a publishing occupant to stop their video, releasing the camera and ceasing forwarding of their video to other occupants, without disrupting audio or text chat on the same connection.

#### Scenario: Occupant stops video

- **WHEN** a publishing occupant activates the "Stop Video" control
- **THEN** the client stops and releases the camera track and the SFU stops forwarding that occupant's video, while any active audio and text chat continue

#### Scenario: Cleanup on leave or disconnect

- **WHEN** a publishing occupant leaves the room, is kicked, or disconnects
- **THEN** their video publishing is torn down and other occupants stop receiving their video

### Requirement: Left-nav video controls

The chat screen SHALL present, in the left navigation menu alongside the audio controls, a "Start Video" control when the occupant is not publishing video and a "Stop Video" control when the occupant is publishing video.

#### Scenario: Toggle control reflects state

- **WHEN** the occupant is not publishing video
- **THEN** the left nav shows "Start Video"; and after starting, it shows "Stop Video"

### Requirement: Remote video rendering

The chat screen SHALL render each remote occupant's forwarded video stream in a visible video element, and SHALL show the publishing occupant a local self-view of their own camera.

#### Scenario: Remote video appears

- **WHEN** a remote occupant is publishing video
- **THEN** their video stream is displayed in a video element on the chat screen

#### Scenario: Local self-view

- **WHEN** the local occupant is publishing video
- **THEN** the client displays a muted local self-view of their own camera

### Requirement: Video presence signaling

The system SHALL broadcast `video-on` when an occupant starts publishing video and `video-off` when they stop, and SHALL expose a per-occupant video-publishing flag in occupant views so clients can render an indicator.

#### Scenario: Video-on broadcast

- **WHEN** an occupant starts publishing video
- **THEN** the server broadcasts a `video-on` presence action and marks that occupant as publishing video in occupant views

#### Scenario: Video-off broadcast

- **WHEN** an occupant stops publishing video or is torn down
- **THEN** the server broadcasts a `video-off` presence action and clears that occupant's video-publishing flag

#### Scenario: Video publishing indicator

- **WHEN** an occupant is publishing video
- **THEN** a video indicator is shown next to that occupant in the occupant list

### Requirement: Video metrics

The system SHALL expose Prometheus metrics for video: a gauge of current video publishers and a counter of video RTP packets forwarded, updated alongside the existing audio collectors.

#### Scenario: Publisher gauge tracks count

- **WHEN** an occupant starts and later stops publishing video
- **THEN** the video publishers gauge increments on start and decrements on stop

#### Scenario: Forwarded counter increments

- **WHEN** the SFU forwards a video RTP packet between occupants
- **THEN** the video packets-forwarded counter increases
