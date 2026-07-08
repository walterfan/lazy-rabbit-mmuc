# Architecture Decision Records

<!-- maintained-by: human+ai -->

ADRs capture the **why** behind significant decisions. Humans supply context and
motivation; AI may research alternatives and consequences.

Use `template.md` as the starting point. Number sequentially (`0001-*.md`).

## Index

| ADR | Title | Status |
|-----|-------|--------|
| [0001](0001-server-side-sfu-for-audio.md) | Use a server-side SFU (Pion) for audio, not a client mesh | accepted |
| [0002](0002-single-muxed-udp-port.md) | Use a single muxed UDP port for SRTP media | accepted |

> ADR context/decision sections are AI-drafted from observed code and marked
> `review_status: pending`. A human should confirm the "why" and set `approved`.

Candidate decisions still worth documenting (human to author the rationale):

- **In-memory ephemeral** chat state with `RoomRegistry` as the persistence seam.
- **Pure-Go SQLite** (`modernc.org/sqlite`) for the user store.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
