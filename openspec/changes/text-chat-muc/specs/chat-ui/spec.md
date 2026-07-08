## ADDED Requirements

### Requirement: Entry screen with room number, name, and optional password
The frontend SHALL present an entry screen with a required room-number input, a required name input, an optional password input, and a single Join action that creates or joins the room in one step. The password entered by the first occupant sets the room password; the password entered by later occupants is used to authorize the join.

#### Scenario: User fills entry form and joins
- **WHEN** a user enters room number `1234` and name `alice` and activates Join
- **THEN** the app opens a WebSocket connection and sends a `join` envelope with room `1234` and name `alice`

#### Scenario: User joins with a password
- **WHEN** a user enters room number `1234`, name `alice`, and password `secret` and activates Join
- **THEN** the app sends a `join` envelope including the `password` field

#### Scenario: Join disabled until required inputs valid
- **WHEN** either the room number or the name is empty
- **THEN** the Join action is disabled or blocked and no connection attempt is made
- **AND** the empty password field does not block Join (password is optional)

### Requirement: Transition to chat screen on successful join
The frontend SHALL switch from the entry screen to the chat screen when it receives a `roster` envelope, and SHALL render the occupant list from that roster.

#### Scenario: Roster received shows chat screen
- **WHEN** the app receives a `roster` envelope after joining room `1234`
- **THEN** the chat screen is shown with the occupant list populated from the roster

### Requirement: Display join errors inline
The frontend SHALL remain on the entry screen and display an inline error message when it receives an `error` envelope in response to a join.

#### Scenario: Duplicate nickname surfaces error
- **WHEN** the app receives an `error` envelope indicating the nickname is taken
- **THEN** the app stays on the entry screen and shows the error message to the user

### Requirement: Chat screen message send and display
The chat screen SHALL provide a composer to type and send text messages and SHALL append incoming `message` envelopes to a scrolling message list showing sender and body.

#### Scenario: User sends a message
- **WHEN** the user types `hello` in the composer and submits
- **THEN** the app sends a `message` envelope with body `hello` for the current room

#### Scenario: Incoming message rendered
- **WHEN** the app receives a `message` envelope with sender `bob` and body `hi`
- **THEN** the message list appends an entry showing `bob` and `hi`

### Requirement: Live occupant list updates
The chat screen SHALL update the displayed occupant list when it receives `presence` envelopes for occupants joining or leaving.

#### Scenario: Occupant join updates list
- **WHEN** the app receives a `presence` envelope indicating `carol` joined
- **THEN** the occupant list adds `carol`

#### Scenario: Occupant leave updates list
- **WHEN** the app receives a `presence` envelope indicating `carol` left
- **THEN** the occupant list removes `carol`
