## ADDED Requirements

### Requirement: Host may kick an occupant
The system SHALL allow the room owner (host) to remove another occupant from the room by name. On a kick, the system SHALL remove the target occupant, close the target's WebSocket connection, and broadcast the resulting presence change to remaining occupants.

#### Scenario: Host kicks a participant
- **WHEN** the host of room `123456` issues a kick for occupant `bob`
- **THEN** the system removes `bob` from the room and closes `bob`'s connection
- **AND** remaining occupants receive a presence event indicating `bob` left

#### Scenario: Kicked user is notified
- **WHEN** occupant `bob` is kicked from room `123456`
- **THEN** `bob` receives a `kicked` notification before the connection closes

### Requirement: Only the host may kick
The system SHALL reject a kick request from any occupant who is not the room owner and SHALL NOT remove anyone.

#### Scenario: Non-host kick rejected
- **WHEN** a participant (not the owner) issues a kick for another occupant
- **THEN** the system rejects the request with an authorization error and removes no one

### Requirement: Host cannot kick self
The system SHALL reject a kick whose target is the host themselves.

#### Scenario: Self-kick rejected
- **WHEN** the host issues a kick targeting their own name
- **THEN** the system rejects the request with a validation error

### Requirement: Kicking an absent occupant
The system SHALL reject a kick whose target is not a current occupant of the room.

#### Scenario: Unknown target rejected
- **WHEN** the host issues a kick for a name that is not in the room
- **THEN** the system responds with an error and removes no one

### Requirement: Kicked user may rejoin
The system SHALL allow a kicked user to rejoin the room later, unless they are kicked again.

#### Scenario: Rejoin after kick
- **WHEN** `bob` is kicked from room `123456` and then joins room `123456` again
- **THEN** the system admits `bob` as a new occupant
