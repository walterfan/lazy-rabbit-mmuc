## ADDED Requirements

### Requirement: Presence events carry timestamp and reason

Join and leave presence events SHALL include the affected occupant's name, a timestamp, and a reason indicating why the event occurred: `joined`, `left` (voluntary), `disconnected` (connection lost), or `kicked`. The single `Envelope` shape SHALL be preserved; the added fields SHALL be additive so older clients ignore them.

#### Scenario: Join event includes timestamp

- **WHEN** an occupant joins a room
- **THEN** other occupants receive a presence event with the joiner's name, reason `joined`, and a timestamp

#### Scenario: Voluntary leave carries reason left

- **WHEN** an occupant explicitly leaves
- **THEN** remaining occupants receive a presence event with reason `left` and a timestamp

#### Scenario: Disconnect carries reason disconnected

- **WHEN** an occupant's connection is dropped
- **THEN** remaining occupants receive a presence event with reason `disconnected` and a timestamp

#### Scenario: Kick carries reason kicked

- **WHEN** an owner kicks an occupant
- **THEN** remaining occupants receive a presence event for the kicked occupant with reason `kicked` and a timestamp

### Requirement: Notification not sent to the joining occupant

A join presence event SHALL be delivered to existing occupants only, not to the occupant who just joined; the joiner receives the roster (and history) instead.

#### Scenario: Joiner does not receive own join notice

- **WHEN** an occupant joins a room
- **THEN** the joining occupant does not receive a `joined` presence event about themselves, while existing occupants do

### Requirement: Frontend surfaces join/leave notices

The chat UI SHALL surface join and leave presence events as lightweight in-chat system notices, in addition to updating the roster/presence indicator. System notices SHALL be visually distinguishable from normal chat messages.

#### Scenario: Join notice appears in chat

- **WHEN** the client receives a `joined` presence event
- **THEN** the UI shows an in-chat system notice naming the occupant who joined, distinct from normal messages

#### Scenario: Leave notice appears in chat

- **WHEN** the client receives a `left`, `disconnected`, or `kicked` presence event
- **THEN** the UI shows an in-chat system notice describing the occupant leaving with the corresponding reason
