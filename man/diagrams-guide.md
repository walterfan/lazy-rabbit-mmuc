# Appendix-03: Diagram Quick Reference

<!-- maintained-by: human+ai -->

This PKB uses **Mermaid** diagrams (rendered natively by GitHub and by Sphinx via
`myst_fence_as_directive = ["mermaid"]`). Prefer diagrams for architecture (C4)
and workflows (sequences).

## Flowchart (used for C4 container/component)

````markdown
```mermaid
flowchart TD
    A["Browser SPA"] -->|WSS JSON Envelope| B["Gin /ws"]
    B --> C["hub actor"]
    C --> D["domain.Room"]
    C -->|offer/answer/ICE| E["RoomSFU (Pion)"]
    A -.->|WebRTC/SRTP audio| E
```
````

- Solid arrows = WebSocket/JSON control plane.
- Dotted arrows (`-.->`) = WebRTC media / bridged callbacks.

## Sequence (used for workflows)

````markdown
```mermaid
sequenceDiagram
    participant C as Client
    participant H as hub actor
    participant O as Others
    C->>H: hubCmd{message, body}
    H->>H: Room.NewMessage → seq++, history
    H-->>O: Envelope{message, seq, ts}
```
````

## Conventions in this repo

- Quote node labels that contain slashes or parentheses: `A["/ws · /api/*"]`.
- Use `<br/>` for line breaks inside labels.
- Keep the **Code** (C4 L4) level selective — reference functions/files, don't
  diagram everything.
- Mirror terminology from the code (`hub`, `RoomSFU`, `Envelope`, `serveConn`).

See [02. Architecture](02-architecture.md) and [06. Workflows](06-workflows.md)
for real examples.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
