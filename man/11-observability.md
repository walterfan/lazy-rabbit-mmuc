# 11. Observability

<!-- maintained-by: human+ai -->

## Endpoints

- **Health**: `GET /healthz` → `ok` (liveness; used by Docker/k8s probes).
- **Metrics**: `GET /metrics` → Prometheus exposition
  (`internal/metrics/metrics.go`, wired from the hub/SFU).

## Metrics (Prometheus)

| Metric | Type | Meaning |
|--------|------|---------|
| `chat_rooms_active` | gauge | Active rooms |
| `chat_occupants_connected` | gauge | Connected occupants across rooms |
| `chat_messages_broadcast_total` | counter | Text messages broadcast |
| `chat_connections_accepted_total` | counter | WebSocket connections accepted |
| `chat_history_messages` | gauge | Messages retained in room history |
| `chat_presence_transitions_total` | counter | Join/leave/disconnect/kick transitions |
| `chat_audio_publishers` | gauge | Occupants currently publishing audio |
| `chat_audio_packets_forwarded_total` | counter | Audio (RTP) packets forwarded by the SFU |
| `chat_audio_negotiations_total` | counter (labeled `outcome`) | Audio negotiations by success/failure |

## Suggested dashboards / alerts

`[NEEDS INPUT: no dashboards or alert rules are committed to the repo yet.]`
Reasonable starting points once a Prometheus/Grafana stack is attached:

- **Health**: alert if `up`/`/healthz` fails.
- **Traffic**: rate of `chat_messages_broadcast_total`,
  `chat_connections_accepted_total`.
- **Audio health**: `chat_audio_publishers`, forward-rate of
  `chat_audio_packets_forwarded_total`, and failure ratio from
  `chat_audio_negotiations_total{outcome="failure"}`.
- **Capacity**: `chat_rooms_active`, `chat_occupants_connected` (single-pod, so
  these bound one process).

## Logging

The server logs startup config (settings, static dir, listen address, TLS mode)
and runtime errors to stdout/stderr (captured to `./.server.log` in background
mode). There is no structured-logging framework configured today.
`[NEEDS INPUT: adopt structured logging + correlation IDs if request tracing is
needed.]`

## Tracing

No distributed tracing is configured. `[NEEDS INPUT: add OpenTelemetry if the
system grows beyond a single process.]`

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
