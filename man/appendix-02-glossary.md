# Appendix-02: Glossary

<!-- maintained-by: human+ai -->

| Term | Definition |
|------|------------|
| **MUC** | Multi-User Chat — XMPP-style chat rooms; the model this app follows. |
| **Room** | A chat space keyed by a 6–9 digit number; holds occupants, sequence, and bounded history. |
| **Occupant** | A member of a room; has a `Role` (owner/participant) and `Presence` (online/offline). |
| **Host / Owner** | The first joiner of a room; may set a password and kick occupants. |
| **Envelope** | The single JSON message type carried over the `/ws` WebSocket for all real-time traffic. |
| **Hub** | The per-room actor goroutine that owns `domain.Room` and serializes all access. |
| **Single-writer** | The rule that only one goroutine writes to a given WebSocket (gorilla forbids concurrent writes). |
| **SFU** | Selective Forwarding Unit — the server receives each publisher's audio and forwards it to other occupants (not a mesh). |
| **Pion** | The Go WebRTC library (`github.com/pion/webrtc/v4`) powering the audio SFU. |
| **Opus** | The audio codec used for published tracks. |
| **SRTP** | Secure RTP — the encrypted media transport used by WebRTC (over UDP). |
| **ICE / STUN / TURN** | Connectivity establishment; STUN discovers reflexive candidates, TURN relays for symmetric NAT. |
| **UDP mux** | Pion `SetICEUDPMux` — all peer connections share one UDP port (`UDP_MUX_PORT`). |
| **Renegotiation** | A fresh offer/answer to add a new publisher's track to existing peers. |
| **Presence** | Online/offline state and join/leave/disconnect/kick + audio-on/off events. |
| **Roster** | The full occupant list sent to a client on join. |
| **History** | Bounded per-room recent messages replayed to late joiners (default cap 100). |
| **depguard** | golangci-lint rule enforcing that `domain` imports no web/WebRTC packages. |
| **MDD** | Metrics-Driven Development — acceptance targets in `docs/mdd-targets.md`. |
| **PKB** | Project Knowledge Base — this `man/` documentation set. |

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
