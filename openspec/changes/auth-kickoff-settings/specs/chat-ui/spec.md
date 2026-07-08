## ADDED Requirements

### Requirement: Real login and signup flows
The frontend SHALL provide working Login and Signup forms that call the auth API. On successful login the app SHALL store the returned token and use it when joining a room; on logout the app SHALL discard the token.

#### Scenario: Login stores token
- **WHEN** a user logs in with valid credentials
- **THEN** the app stores the returned token and shows the logged-in state (username + Logout)

#### Scenario: Signup then login
- **WHEN** a user signs up successfully
- **THEN** the app allows them to log in and obtain a token

#### Scenario: Auth error surfaced
- **WHEN** login or signup fails
- **THEN** the app displays the server's error message and does not change auth state

### Requirement: Token used on join
The frontend SHALL include the stored auth token in the `join` envelope when the user is logged in.

#### Scenario: Join sends token when logged in
- **WHEN** a logged-in user joins a room
- **THEN** the `join` envelope includes the stored token

### Requirement: Functional host Kickoff
The chat screen SHALL show the Kickoff control only to the room owner and SHALL send a `kick` envelope for the selected occupant. A non-owner SHALL NOT see the Kickoff control.

#### Scenario: Host kicks selected occupant
- **WHEN** the host selects occupant `bob` and activates Kickoff
- **THEN** the app sends a `kick` envelope naming `bob`

#### Scenario: Participant has no kickoff
- **WHEN** the current user is not the room owner
- **THEN** the Kickoff control is not shown

### Requirement: Kicked user returns to entry
The frontend SHALL, on receiving a `kicked` envelope, leave the chat screen and return to the entry screen with an informational message.

#### Scenario: Kicked returns to entry
- **WHEN** the app receives a `kicked` envelope
- **THEN** the app shows the entry screen and displays that the user was removed by the host

### Requirement: Setting page shows effective policy and enforces rules
The Setting page SHALL fetch and display the read-only server settings (allow-guests, enforce-password, room-number rule, room-password rule). The entry screen SHALL validate the room number and password inputs against those rules before attempting to join.

#### Scenario: Setting page displays policy
- **WHEN** the user opens the Setting page
- **THEN** it displays the four effective settings fetched from the server

#### Scenario: Client-side rule validation
- **WHEN** the room-number rule is 6–9 digits and the user enters `123`
- **THEN** the entry screen marks the input invalid and blocks Join before contacting the server
