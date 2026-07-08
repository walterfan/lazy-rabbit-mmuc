## ADDED Requirements

### Requirement: Audio signaling over the existing WebSocket

The server SHALL carry WebRTC audio negotiation over the existing `/ws` WebSocket using the reserved envelope types `webrtc-offer`, `webrtc-answer`, and `webrtc-ice`. Signaling messages SHALL only be accepted from an occupant who has already joined a room. Audio media SHALL NOT flow through the envelope; only SDP and ICE metadata use the envelope. Text, presence, and message ordering SHALL continue to work unchanged while audio signaling is in progress.

#### Scenario: Offer before join is rejected

- **WHEN** a connection that has not joined a room sends a `webrtc-offer`
- **THEN** the server replies with an `error` envelope (code `not_joined`) and keeps the connection open

#### Scenario: Text keeps flowing during audio negotiation

- **WHEN** an occupant is negotiating audio and another occupant sends a chat message
- **THEN** the chat message is broadcast and delivered with correct sequence ordering, unaffected by the audio negotiation

#### Scenario: Unknown signaling variant does not drop the connection

- **WHEN** a client sends a malformed or unrecognized signaling envelope
- **THEN** the server replies with an `error` envelope and does not close the connection

### Requirement: Occupant can publish a mic audio track

An occupant SHALL be able to join audio by sending a `webrtc-offer`; the server SHALL create a peer connection for that occupant, accept a single inbound Opus audio track, and respond with a `webrtc-answer`. ICE candidates SHALL be relayed in both directions using `webrtc-ice`. The server SHALL negotiate at most one audio publish per occupant.

#### Scenario: Offer is answered

- **WHEN** a joined occupant sends a valid `webrtc-offer` with an audio track
- **THEN** the server creates a peer connection and replies with a `webrtc-answer` addressed to that occupant

#### Scenario: ICE candidates are relayed

- **WHEN** the client or server produces an ICE candidate during negotiation
- **THEN** the candidate is delivered to the other side via a `webrtc-ice` envelope on the same WebSocket

#### Scenario: Peer connection reaches connected state

- **WHEN** offer/answer and ICE exchange complete successfully
- **THEN** the occupant's server-side peer connection transitions to a connected state and the occupant is marked as audio-publishing

### Requirement: Server forwards audio to co-occupants (SFU)

The server SHALL act as a selective forwarding unit: audio received from a publishing occupant SHALL be forwarded to every other occupant of the same room who has an established peer connection, and SHALL NOT be echoed back to the sender. Audio SHALL NOT be forwarded across different rooms.

#### Scenario: Two publishers hear each other

- **WHEN** two occupants of the same room are both publishing audio
- **THEN** each receives the other's forwarded audio track and neither receives its own

#### Scenario: No cross-room forwarding

- **WHEN** occupants in two different rooms are publishing audio
- **THEN** audio from one room is never forwarded to occupants of the other room

#### Scenario: Late audio joiner receives current publishers

- **WHEN** an occupant joins audio while others are already publishing
- **THEN** the new occupant's peer connection is set up to receive the existing publishers' forwarded tracks

### Requirement: Audio presence is visible to occupants

The protocol SHALL signal which occupants are currently publishing audio so clients can render an audio indicator. This signal SHALL be additive to the existing presence/roster data and SHALL NOT break clients that ignore it.

#### Scenario: Publishing state surfaced

- **WHEN** an occupant starts or stops publishing audio
- **THEN** remaining occupants receive an additive signal reflecting that occupant's audio-publishing state

### Requirement: Client-side mute

An occupant SHALL be able to mute and unmute their published audio locally without renegotiating the peer connection. While muted, the occupant's audio SHALL NOT be forwarded to others.

#### Scenario: Mute stops outbound audio

- **WHEN** a publishing occupant mutes
- **THEN** no further audio from that occupant is forwarded to other occupants until they unmute, and the peer connection remains established

### Requirement: Peer connection teardown on exit

The server SHALL close an occupant's peer connection and stop forwarding their audio when the occupant leaves explicitly, disconnects, or is kicked. Remaining occupants SHALL stop receiving that occupant's audio. When a room is removed, all its peer connections and forwarded tracks SHALL be released.

#### Scenario: Explicit leave tears down audio

- **WHEN** a publishing occupant sends an explicit leave
- **THEN** the server closes their peer connection and remaining occupants stop receiving their audio

#### Scenario: Disconnect tears down audio

- **WHEN** a publishing occupant's connection is lost
- **THEN** the server closes their peer connection and releases their forwarded tracks

#### Scenario: Kick tears down audio

- **WHEN** the room owner kicks a publishing occupant
- **THEN** the kicked occupant's peer connection is closed and their audio is no longer forwarded

#### Scenario: Room removal releases all audio resources

- **WHEN** the last occupant leaves and the room is removed
- **THEN** all peer connections and forwarded tracks for that room are released

### Requirement: Configurable ICE (STUN/TURN) and UDP transport

The server SHALL expose ICE configuration (STUN and optional TURN servers) to the browser via the settings endpoint, and SHALL use a configurable single muxed UDP port for SRTP media. ICE settings SHALL be configuration-driven and SHALL have working defaults for local/LAN use.

#### Scenario: Client receives ICE configuration

- **WHEN** the frontend requests server settings
- **THEN** the response includes the configured ICE servers (STUN, and TURN when configured) for the browser to build its peer connection

#### Scenario: Media uses the configured UDP port

- **WHEN** the server starts with a configured UDP mux port
- **THEN** all SRTP media for peer connections is multiplexed over that single UDP port
