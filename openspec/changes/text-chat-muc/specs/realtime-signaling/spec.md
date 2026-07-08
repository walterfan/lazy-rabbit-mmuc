## ADDED Requirements

### Requirement: WebSocket connection endpoint
The system SHALL expose a WebSocket endpoint that a client uses to connect, join a room, and exchange real-time messages.

#### Scenario: Client establishes WebSocket connection
- **WHEN** a client opens a WebSocket connection to the signaling endpoint
- **THEN** the server accepts the connection and awaits a join message

### Requirement: JSON message envelope
The system SHALL exchange all messages as JSON envelopes containing a `type` field, and SHALL support at minimum the types `join`, `leave`, `presence`, `message`, `roster`, and `error`.

#### Scenario: Envelope with known type is processed
- **WHEN** the server receives an envelope with `type: "message"` from a joined occupant
- **THEN** the server processes it as a text message

#### Scenario: Envelope with unknown type is rejected
- **WHEN** the server receives an envelope with an unrecognized `type`
- **THEN** the server responds with an `error` envelope and does not disconnect the client

### Requirement: Join handshake
The system SHALL require a client to send a `join` envelope specifying room number and name (with an optional `password` field) before any `message` envelope, and SHALL respond with a `roster` envelope on success or an `error` envelope on failure. On an authorization or validation failure, the server SHALL keep the connection open so the client can retry.

#### Scenario: Successful join returns roster
- **WHEN** a client sends a valid `join` envelope for room `1234` with name `alice`
- **THEN** the server admits the client and returns a `roster` envelope with the current occupant list

#### Scenario: Join with password field for protected room
- **WHEN** a client sends a `join` envelope for password-protected room `1234` including a matching `password` field
- **THEN** the server admits the client and returns a `roster` envelope

#### Scenario: Failed join keeps connection open
- **WHEN** a `join` envelope is rejected for a wrong password or duplicate name
- **THEN** the server returns an `error` envelope and does not close the connection

#### Scenario: Message before join rejected
- **WHEN** a client sends a `message` envelope before any successful `join`
- **THEN** the server responds with an `error` envelope and does not broadcast the message

### Requirement: Malformed frame handling
The system SHALL respond to a malformed or non-JSON frame with an `error` envelope and SHALL NOT crash the connection or the server.

#### Scenario: Non-JSON frame handled gracefully
- **WHEN** a client sends a frame that is not valid JSON
- **THEN** the server returns an `error` envelope and keeps the connection open

### Requirement: Extensible for future WebRTC negotiation
The envelope protocol SHALL be extensible so that future WebRTC signaling message types (offer, answer, ICE candidate) can be added without breaking existing `join`, `message`, and `presence` handling.

#### Scenario: Unknown future type does not break text flow
- **WHEN** a client sends an envelope with a future `type` such as `webrtc-offer` that is not yet implemented
- **THEN** the server returns an `error` envelope for that type while continuing to serve `message` and `presence` traffic normally
