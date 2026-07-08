# Appendix-04: Documentation Changelog

<!-- maintained-by: human+ai -->

Tracks changes to this Project Knowledge Base (`man/`). Code/feature changes
belong in a separate `<project-root>/CHANGELOG.md`.

## 2026-07-08 — Initial PKB

- Created the standard page set under `man/`: `00`–`12`, `ai-guide`, appendices
  (FAQ, glossary, diagrams), and this changelog.
- Documented the actor/single-writer architecture, the WebRTC/Pion SFU audio
  path, the `Envelope` protocol, workflows (join/message/leave/kick/audio),
  conventions, build/test gates, runbook, and observability metrics.
- Established `adr/` and `changes/` directories for future decisions and change
  proposals.
- Facts verified against source at an uncommitted working tree (default port
  `:8750`; Go 1.26.3; Pion WebRTC v4.2.16; Vue 3 / Vite 6).
- Recorded ADR-0001 (server-side SFU over client mesh) and ADR-0002 (single
  muxed UDP port); updated `adr/index.md`.
- All pages marked `review_status: pending` — awaiting human review.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
