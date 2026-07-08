# 0002. Use a single muxed UDP port for SRTP media

<!-- maintained-by: human+ai -->

- **Status**: accepted
- **Date**: 2026-07-08
- **Deciders**: Walter Fan

## Context

<!-- HUMAN-AUTHORED: confirm/adjust the forces below. -->

WebRTC media (SRTP) flows over UDP. By default Pion/ICE allocates **ephemeral**
UDP ports per peer connection, which is awkward to expose through Docker port
mappings, Kubernetes Services, and firewalls. We deploy as a single pod and want
audio reachable with the least networking friction.

## Decision

Bind **one UDP port** for all peer connections via Pion
`SettingEngine.SetICEUDPMux`, configured by `UDP_MUX_PORT`
(`internal/sfu/api.go`). Deploy manifests expose that single port
(`deploy/docker-compose.yaml` publishes `${UDP_MUX_PORT}/udp`; `deploy/k8s/`
exposes a `media` UDP port). STUN/TURN are configuration-driven and advertised to
the browser via `/api/settings`.

## Alternatives considered

- **Ephemeral UDP port range** (`SetEphemeralUDPPortRange`) — Pros: parallelism
  across many ports. Cons: must expose/forward a whole range in every
  environment; harder to firewall; more fragile in containers. Rejected: too much
  networking surface for a single-pod app.
- **Default (OS-assigned) ephemeral ports** — Cons: effectively impossible to
  expose deterministically behind NAT/containers. Rejected.

## Consequences

- **Positive**: exactly one UDP port to open/forward; simple compose/k8s config;
  predictable firewall rules.
- **Negative / follow-ups**:
  - All media multiplexes over one port — acceptable at current scale; revisit if
    a single port becomes a bottleneck.
  - The muxed UDP port must route to the **one** pod (reinforces the single-pod
    constraint from ADR-0001).
  - Cross-network audio behind symmetric NAT still needs **TURN**
    (`TURN_URLS` + credentials); STUN alone is insufficient there.

## References

- `internal/sfu/api.go` (`NewAPI`, `SetICEUDPMux`)
- `deploy/docker-compose.yaml`, `deploy/k8s/{deployment,service}.yaml`
- `deploy/README.md` (audio / TURN / single-pod notes)

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
