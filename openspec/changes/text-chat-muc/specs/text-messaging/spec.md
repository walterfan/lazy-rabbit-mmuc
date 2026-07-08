## ADDED Requirements

### Requirement: Send text message to room
The system SHALL allow a room occupant to send a text message to the room, and SHALL broadcast that message to all current occupants including the sender.

#### Scenario: Message broadcast to all occupants
- **WHEN** occupant `alice` sends the text `hello` to room `general` containing `alice` and `bob`
- **THEN** both `alice` and `bob` receive a message event with body `hello` and sender `alice`

### Requirement: Reject messages from non-occupants
The system SHALL reject any text message whose sender is not a current occupant of the target room and SHALL NOT broadcast it.

#### Scenario: Non-occupant message rejected
- **WHEN** a client that has not joined room `general` attempts to send a text to `general`
- **THEN** the system rejects the message with an error and broadcasts nothing

### Requirement: Message metadata
The system SHALL stamp each broadcast message with a server-assigned monotonically non-decreasing sequence number, a sender nickname, the room name, and a server timestamp.

#### Scenario: Message carries metadata
- **WHEN** occupant `alice` sends a text to room `general`
- **THEN** the broadcast message includes a sequence number, sender `alice`, room `general`, and a server timestamp

### Requirement: Message ordering
The system SHALL deliver messages within a room in the order it assigns sequence numbers, so that all occupants observe the same relative ordering.

#### Scenario: Consistent ordering across occupants
- **WHEN** `alice` sends `m1` then `bob` sends `m2` in room `general`
- **THEN** every occupant receives `m1` with a lower sequence number than `m2`

### Requirement: Message body validation
The system SHALL reject a text message with an empty body or a body exceeding the configured maximum length.

#### Scenario: Empty body rejected
- **WHEN** an occupant sends a text message with an empty body
- **THEN** the system rejects the message with a validation error

#### Scenario: Oversized body rejected
- **WHEN** an occupant sends a text message whose body exceeds the maximum length
- **THEN** the system rejects the message with a validation error
