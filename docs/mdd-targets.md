# MDD Acceptance Targets

Metrics-Driven Development targets. These are the measured acceptance signals
for each phase, checked via the Prometheus `/metrics` endpoint and the load
script (`scripts/loadtest`).

## Metrics exposed (`/metrics`)
- `chat_rooms_active` (gauge) — active rooms
- `chat_occupants_connected` (gauge) — connected occupants across all rooms
- `chat_messages_broadcast_total` (counter) — text messages broadcast
- `chat_connections_accepted_total` (counter) — WebSocket connections accepted

## Phase-1 (text chat) targets
| Signal | Target | How verified |
| --- | --- | --- |
| Message broadcast p95 latency | < 50 ms (local, single process) | load script timing |
| Sustained throughput | >= 200 msgs/sec in a 10-occupant room | load script over 10 s |
| Gauge accuracy | rooms/occupants gauges correct within one scrape (1 s) | integration + load script |
| Race safety | zero races under `go test -race` | CI gate |

## Acceptance
A milestone is accepted only when the relevant scenarios pass under
`make verify` and, for M4, the load script reports numbers meeting the table
above.
