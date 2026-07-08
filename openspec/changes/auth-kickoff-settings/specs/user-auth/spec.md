## ADDED Requirements

### Requirement: User signup
The system SHALL allow a new user to sign up with a username and password, SHALL store the user with a securely hashed password in the persistent user store, and SHALL reject a signup whose username already exists.

#### Scenario: Successful signup
- **WHEN** a user submits signup with a unique username and a valid password
- **THEN** the system creates the account, stores the password only as a hash, and responds with success

#### Scenario: Duplicate username rejected
- **WHEN** a user submits signup with a username that already exists
- **THEN** the system rejects the signup with a conflict error and creates no account

#### Scenario: Invalid credentials rejected
- **WHEN** a user submits signup with an empty username or a password that fails policy
- **THEN** the system rejects the signup with a validation error

### Requirement: User login issues a token
The system SHALL verify login credentials against the stored password hash and, on success, SHALL issue a signed JWT that identifies the user and has a bounded expiry.

#### Scenario: Successful login
- **WHEN** a user submits login with correct username and password
- **THEN** the system returns a signed JWT carrying the username and an expiry

#### Scenario: Wrong password rejected
- **WHEN** a user submits login with an incorrect password
- **THEN** the system rejects the login with an authentication error and issues no token

#### Scenario: Unknown user rejected
- **WHEN** a user submits login for a username that does not exist
- **THEN** the system rejects the login with an authentication error

### Requirement: Token verification
The system SHALL verify a presented JWT's signature and expiry and SHALL treat only a valid, unexpired token as an authenticated identity.

#### Scenario: Valid token accepted
- **WHEN** a client presents a JWT signed by the server and not expired
- **THEN** the system accepts it and resolves the authenticated username

#### Scenario: Tampered or expired token rejected
- **WHEN** a client presents a JWT with an invalid signature or past its expiry
- **THEN** the system rejects it as unauthenticated

### Requirement: Persisted user store
The system SHALL persist user accounts so that registered users survive a server restart.

#### Scenario: Account survives restart
- **WHEN** a user signs up, the server restarts, and the same user logs in
- **THEN** the login succeeds against the persisted account

### Requirement: Guest join policy
The system SHALL, when guest access is disabled by settings, require a valid authentication token to join a room, and SHALL, when guest access is enabled, allow joining without a token.

#### Scenario: Guest blocked when guests disabled
- **WHEN** guest access is disabled and a client joins without a valid token
- **THEN** the system rejects the join with an authorization error

#### Scenario: Authenticated join when guests disabled
- **WHEN** guest access is disabled and a client joins with a valid token
- **THEN** the system admits the client using the token's username

#### Scenario: Guest allowed when guests enabled
- **WHEN** guest access is enabled and a client joins without a token
- **THEN** the system admits the client as a guest
