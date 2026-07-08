## ADDED Requirements

### Requirement: Metrics endpoint
The system SHALL expose a Prometheus-compatible metrics endpoint that reports the current state of chat activity.

#### Scenario: Metrics endpoint scrapeable
- **WHEN** a Prometheus client scrapes the metrics endpoint
- **THEN** the server responds with metrics in Prometheus text exposition format

### Requirement: Room and occupant gauges
The system SHALL expose gauge metrics for the number of active rooms and the number of connected occupants.

#### Scenario: Gauges reflect current state
- **WHEN** two rooms are active with three total occupants
- **THEN** the active-rooms gauge reads `2` and the occupants gauge reads `3`

### Requirement: Message and connection counters
The system SHALL expose counter metrics for total text messages broadcast and total WebSocket connections accepted.

#### Scenario: Message counter increments on broadcast
- **WHEN** a text message is broadcast to a room
- **THEN** the messages-broadcast counter increases by at least one

#### Scenario: Connection counter increments on connect
- **WHEN** a new WebSocket connection is accepted
- **THEN** the connections-accepted counter increases by one

### Requirement: Metrics-driven acceptance signals
The system SHALL define target metric thresholds that serve as acceptance signals for each phase, so that development is validated against measured behavior.

#### Scenario: Message throughput target observable
- **WHEN** a load scenario sends messages across occupants in a room
- **THEN** the messages-per-second rate is observable via the metrics endpoint for comparison against the phase target
