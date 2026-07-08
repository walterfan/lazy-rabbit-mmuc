## ADDED Requirements

### Requirement: Join honors authentication policy
The system SHALL, on join, apply the guest-access policy: when guests are disabled, a valid authentication token is required and the occupant name SHALL be taken from the token's username; when guests are enabled, a client may join without a token using a supplied name.

#### Scenario: Authenticated name comes from token
- **WHEN** guests are disabled and a client joins room `123456` with a valid token for user `alice`
- **THEN** the occupant is admitted as `alice` regardless of any client-supplied name

#### Scenario: Guest join uses supplied name
- **WHEN** guests are enabled and a client joins room `123456` with name `bob` and no token
- **THEN** the occupant is admitted as `bob`

### Requirement: Join honors room-number and password rules
The system SHALL validate the room number against the configured 6–9 digit rule and, when a password is supplied or required, validate it against the configured room-password rule before creating or joining a room.

#### Scenario: Invalid room number blocks join
- **WHEN** a client joins with room number `12` (too short)
- **THEN** the system rejects the join with a validation error and does not create a room

#### Scenario: Password required under enforcement
- **WHEN** enforce-room-password is true and a client creates room `123456` with no password
- **THEN** the system rejects the join with a validation error

### Requirement: Host role enables moderation
The system SHALL expose which occupant is the room owner so that moderation (kickoff) can be authorized to the host only.

#### Scenario: Owner identified for moderation
- **WHEN** `alice` is the first occupant of room `123456`
- **THEN** the roster marks `alice` as owner and the system authorizes only `alice` to kick others
