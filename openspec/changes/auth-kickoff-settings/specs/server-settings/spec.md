## ADDED Requirements

### Requirement: Startup-configured settings
The system SHALL load its policy settings at startup from environment/config, and these settings SHALL be immutable for the life of the process. The settings SHALL include: allow-guests, enforce-room-password, the room-number rule, and the room-password rule.

#### Scenario: Settings loaded at startup
- **WHEN** the server starts with a given configuration
- **THEN** the loaded settings govern all joins and validations for that process lifetime

#### Scenario: Defaults applied when unset
- **WHEN** a setting is not provided in the configuration
- **THEN** the system applies its documented default for that setting

### Requirement: Settings exposed read-only
The system SHALL expose the effective settings through a read-only API so the frontend can display and enforce them, and SHALL NOT provide an endpoint to mutate settings at runtime.

#### Scenario: Client reads settings
- **WHEN** a client requests the settings endpoint
- **THEN** the system returns the effective allow-guests, enforce-password, room-number rule, and room-password rule
- **AND** no secret values (e.g. JWT signing key) are included

### Requirement: Allow-guests setting
The system SHALL, based on the allow-guests setting, either permit unauthenticated joins or require a valid token to join.

#### Scenario: Guests permitted
- **WHEN** allow-guests is true
- **THEN** an unauthenticated client may join

#### Scenario: Guests forbidden
- **WHEN** allow-guests is false
- **THEN** an unauthenticated client is rejected on join

### Requirement: Enforce-room-password setting
The system SHALL, when enforce-room-password is true, require every room to have a password: creating a room without a password SHALL be rejected, and joining SHALL require the correct password. When false, room passwords remain optional.

#### Scenario: Password required on create when enforced
- **WHEN** enforce-room-password is true and a user creates a room with no password
- **THEN** the system rejects the join with a validation error

#### Scenario: Password optional when not enforced
- **WHEN** enforce-room-password is false and a user creates a room with no password
- **THEN** the system creates an open room

### Requirement: Room-number rule (6–9 digits)
The system SHALL validate that a room number consists of 6 to 9 digits and SHALL reject a join whose room number does not match this rule.

#### Scenario: Valid room number accepted
- **WHEN** a user joins with room number `123456`
- **THEN** the room-number validation passes

#### Scenario: Too-short room number rejected
- **WHEN** a user joins with room number `123`
- **THEN** the system rejects the join with a validation error

#### Scenario: Non-digit room number rejected
- **WHEN** a user joins with room number `12ab56`
- **THEN** the system rejects the join with a validation error

### Requirement: Room-password rule (6–9, configurable charset)
The system SHALL validate a room password as 6 to 9 characters. When the password rule is `digits`, only digits are allowed; when the rule is `alphanumeric`, letters and digits are allowed. A password that violates the length or charset SHALL be rejected.

#### Scenario: Valid digit password under digits rule
- **WHEN** the rule is `digits` and a user sets password `123456`
- **THEN** the password validation passes

#### Scenario: Letters rejected under digits rule
- **WHEN** the rule is `digits` and a user sets password `abc123`
- **THEN** the system rejects the password with a validation error

#### Scenario: Alphanumeric password under alphanumeric rule
- **WHEN** the rule is `alphanumeric` and a user sets password `abc123`
- **THEN** the password validation passes

#### Scenario: Wrong length rejected
- **WHEN** a user sets password `12345` (5 chars)
- **THEN** the system rejects the password with a validation error
