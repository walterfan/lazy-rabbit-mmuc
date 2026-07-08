## ADDED Requirements

### Requirement: Room identity by room number
The system SHALL identify each room by a room number (a user-supplied string, typically numeric such as `1234`) and SHALL treat the room number as the unique room key. The system SHALL reject a join whose room number is empty or does not meet the configured format (e.g., non-empty, within the allowed length).

#### Scenario: Valid room number accepted
- **WHEN** a user submits room number `1234` with a valid nickname
- **THEN** the system resolves the target room to `1234` and proceeds with the join

#### Scenario: Empty room number rejected
- **WHEN** a user submits an empty room number
- **THEN** the system rejects the join with a validation error and does not create or join a room

### Requirement: Room auto-creation on first join
The system SHALL auto-create a room when the first occupant joins a room number that does not yet exist, so that "create" and "join" are a single action from the user's perspective.

#### Scenario: First occupant creates the room
- **WHEN** a user joins room number `1234` and no room `1234` exists
- **THEN** the system creates room `1234` and adds the user as its first occupant

#### Scenario: Subsequent occupant joins existing room
- **WHEN** a user joins room number `1234` that already has occupants
- **THEN** the system adds the user to the existing room `1234` without creating a new one

### Requirement: Nickname assignment and uniqueness
The system SHALL require every user to supply a non-empty name (nickname) when joining, and the name SHALL be unique among the current occupants of that room. The system SHALL reject a join with a missing/empty name or a name already in use in that room. Names in different rooms are independent (uniqueness is per-room).

#### Scenario: Unique name accepted
- **WHEN** a user joins room number `1234` with name `alice` and no occupant named `alice` exists in that room
- **THEN** the system admits the user as occupant `alice`

#### Scenario: Empty name rejected
- **WHEN** a user attempts to join room number `1234` with an empty name
- **THEN** the system rejects the join with a validation error and does not add the user

#### Scenario: Duplicate name rejected
- **WHEN** a user joins room number `1234` with name `alice` and an occupant named `alice` already exists in that room
- **THEN** the system rejects the join with a conflict error and does not add the user

#### Scenario: Same name allowed in different rooms
- **WHEN** `alice` is an occupant of room `1234` and another user joins room `5678` with name `alice`
- **THEN** the system admits the second user as occupant `alice` in room `5678`

### Requirement: Occupant join broadcasts presence
The system SHALL broadcast a presence event to all existing occupants when a new occupant joins, and SHALL send the joining occupant the current full occupant list.

#### Scenario: Join notifies room and syncs list
- **WHEN** `bob` joins room number `1234` that already contains `alice`
- **THEN** `alice` receives a presence event indicating `bob` joined
- **AND** `bob` receives the occupant list containing at least `alice` and `bob`

### Requirement: Occupant leave broadcasts presence
The system SHALL remove an occupant on explicit leave or connection loss and SHALL broadcast a presence event to remaining occupants.

#### Scenario: Explicit leave notifies room
- **WHEN** `bob` leaves room number `1234` while `alice` remains
- **THEN** `alice` receives a presence event indicating `bob` left
- **AND** the room occupant list no longer includes `bob`

#### Scenario: Connection loss removes occupant
- **WHEN** `bob`'s connection to room number `1234` is lost
- **THEN** the system removes `bob` from the room within the connection-timeout window
- **AND** remaining occupants receive a presence event indicating `bob` left

### Requirement: Empty room cleanup
The system SHALL destroy a room when its last occupant leaves.

#### Scenario: Last occupant leaves
- **WHEN** the last occupant leaves room number `1234`
- **THEN** the system removes room number `1234` from active rooms

### Requirement: Occupant roles
The system SHALL assign the role `owner` to the first occupant of a room and `participant` to all others, and SHALL expose each occupant's role in the occupant list.

#### Scenario: First occupant is owner
- **WHEN** `alice` creates room number `1234` by being the first to join
- **THEN** `alice` has role `owner` in the occupant list

#### Scenario: Later occupant is participant
- **WHEN** `bob` joins room number `1234` after `alice`
- **THEN** `bob` has role `participant` in the occupant list

### Requirement: Optional room password set by host
The system SHALL allow the host (the first occupant / owner) to optionally set a room password at the time of creating the room. When a password is set, the system SHALL require every subsequent joiner to supply a matching password. When no password is set, the system SHALL admit joiners without requiring one. The room password SHALL be fixed at creation time for the life of the room.

#### Scenario: Host creates room without password
- **WHEN** `alice` creates room number `1234` and supplies no password
- **THEN** the system creates an open room and later admits `bob` who supplies no password

#### Scenario: Host creates room with password
- **WHEN** `alice` creates room number `1234` and sets password `secret`
- **THEN** the system records the room as password-protected

#### Scenario: Joiner with correct password admitted
- **WHEN** `bob` joins password-protected room `1234` supplying password `secret`
- **THEN** the system admits `bob` as an occupant

#### Scenario: Joiner with wrong password rejected
- **WHEN** `bob` joins password-protected room `1234` supplying password `wrong`
- **THEN** the system rejects the join with an authorization error and does not add `bob`
- **AND** the connection remains open so the client can retry

#### Scenario: Joiner missing required password rejected
- **WHEN** `bob` joins password-protected room `1234` supplying no password
- **THEN** the system rejects the join with an authorization error and does not add `bob`
- **AND** the connection remains open so the client can retry
