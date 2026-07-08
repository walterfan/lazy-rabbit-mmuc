## ADDED Requirements

### Requirement: Join envelope carries optional auth token
The `join` envelope SHALL support an optional `token` field carrying a JWT. The server SHALL, when a token is present, verify it and use its username; when absent, apply the guest policy.

#### Scenario: Join with token
- **WHEN** a client sends a `join` envelope including a valid `token`
- **THEN** the server admits the client under the token's username

#### Scenario: Join with invalid token when guests disabled
- **WHEN** guests are disabled and a `join` envelope carries an invalid `token`
- **THEN** the server replies with an `error` envelope and does not admit the client
- **AND** the connection remains open so the client can retry

### Requirement: Kick control envelope
The protocol SHALL define a `kick` envelope (client→server) that names the target occupant, processed only when the sender is the room owner.

#### Scenario: Host sends kick
- **WHEN** the host sends a `kick` envelope naming occupant `bob`
- **THEN** the server removes `bob` and broadcasts the presence change

#### Scenario: Non-host kick returns error
- **WHEN** a non-owner sends a `kick` envelope
- **THEN** the server replies with an `error` envelope and removes no one

### Requirement: Kicked notification envelope
The protocol SHALL define a `kicked` envelope (server→client) sent to an occupant who is being removed by the host, delivered before the connection is closed.

#### Scenario: Target receives kicked envelope
- **WHEN** the host kicks occupant `bob`
- **THEN** `bob` receives a `kicked` envelope and then the connection closes
