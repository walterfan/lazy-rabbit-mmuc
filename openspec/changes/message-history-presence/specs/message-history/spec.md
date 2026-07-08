## ADDED Requirements

### Requirement: Room retains recent message history

Each room SHALL retain a bounded buffer of its most recent messages in memory. The buffer SHALL hold at most a configured maximum number of messages (default 100); when the limit is exceeded the oldest message SHALL be evicted. Every retained message SHALL preserve its sequence number, sender, body, and timestamp so replay ordering matches the original broadcast order.

#### Scenario: Message appended to history

- **WHEN** an occupant sends a chat message to a room
- **THEN** the message is broadcast to current occupants AND appended to that room's history buffer with its assigned sequence number and timestamp

#### Scenario: History bounded to maximum size

- **WHEN** a room's history already holds the maximum number of messages and a new message is sent
- **THEN** the oldest message is evicted and the new message is retained, keeping the buffer at the maximum size

#### Scenario: History ordered by sequence

- **WHEN** the retained history is read
- **THEN** messages are returned in ascending sequence order, matching the order they were originally broadcast

### Requirement: New occupant receives message history on join

When an occupant successfully joins a room, the system SHALL send that occupant the room's retained message history before or together with the roster, so the newcomer sees recent conversation. The history SHALL be delivered only to the joining occupant and SHALL NOT be re-broadcast to existing occupants.

#### Scenario: Late joiner sees prior messages

- **WHEN** an occupant joins a room that already has retained messages
- **THEN** that occupant receives the retained messages in sequence order and only that occupant receives them

#### Scenario: Joining an empty-history room

- **WHEN** an occupant joins a room that has no retained messages
- **THEN** the occupant receives an empty history and no error

### Requirement: History lifecycle bound to room

Message history SHALL live for the lifetime of the room in memory and SHALL be discarded when the room is removed. History SHALL NOT be shared across rooms.

#### Scenario: History discarded when room empties

- **WHEN** a room becomes empty and is removed from the registry
- **THEN** its retained message history is discarded and is not visible to any future room reusing the same room number
