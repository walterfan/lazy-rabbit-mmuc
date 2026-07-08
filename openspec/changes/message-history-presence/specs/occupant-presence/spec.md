## ADDED Requirements

### Requirement: Occupant carries presence state

Each occupant SHALL have a presence state of either `online` or `offline`. A newly joined occupant SHALL be `online`. The presence state SHALL be included in the occupant view sent over the wire (in the roster and in presence events) so clients can render a status indicator.

#### Scenario: Joined occupant is online

- **WHEN** an occupant successfully joins a room
- **THEN** that occupant's presence state is `online` in the roster sent to occupants

#### Scenario: Occupant view includes presence

- **WHEN** the roster is sent to a client
- **THEN** each occupant entry includes its name, role, and presence state

### Requirement: Occupant marked offline on disconnect

When an occupant's connection is lost (socket closed or dropped) rather than an explicit leave, the occupant SHALL be marked `offline` and SHALL remain visible in the roster. The system SHALL broadcast a presence update reflecting the offline transition to remaining occupants.

#### Scenario: Disconnect marks occupant offline

- **WHEN** an occupant's connection is dropped without an explicit leave
- **THEN** the occupant is marked `offline`, remains in the roster, and remaining occupants receive a presence update indicating the offline state

#### Scenario: Reconnect restores online state

- **WHEN** an occupant who is `offline` rejoins the same room with the same name
- **THEN** the occupant's presence state becomes `online` and remaining occupants receive a presence update indicating the online state

### Requirement: Explicit leave removes occupant

When an occupant explicitly leaves a room, the occupant SHALL be removed from the roster entirely (not merely marked offline), and remaining occupants SHALL receive a presence event indicating the occupant left.

#### Scenario: Explicit leave removes from roster

- **WHEN** an occupant sends an explicit leave command
- **THEN** the occupant is removed from the roster and remaining occupants receive a `left` presence event

### Requirement: Frontend renders presence indicator

The chat UI SHALL display each occupant's presence state with a visible online/offline indicator, and SHALL keep offline occupants listed in the roster.

#### Scenario: Offline occupant shown with indicator

- **WHEN** an occupant in the roster has presence state `offline`
- **THEN** the UI keeps them in the occupant list and shows an offline indicator distinct from online occupants
