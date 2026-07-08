# Appendix-01: FAQ

<!-- maintained-by: human+ai -->

**Q: What port does it run on?**
A: `:8750` by default. Override with `ADDR` (e.g. `ADDR=:9090 ./start.sh`).

**Q: How do I access a specific room by URL?**
A: Open `/rooms/<number>` (e.g. `https://localhost:8750/rooms/111222`). The entry
screen prefills the room number; you still enter a name (and password if required).

**Q: Why can't I see the "Join Audio" / Mute button?**
A: They live in the in-room quick menu, so you must join a room first. Also
hard-reload to clear a stale cache, and confirm `/api/settings` returns
`audioEnabled: true`. See [10. Runbook](10-runbook.md).

**Q: Audio button appears but the mic fails.**
A: Browsers require a secure context. Run `./start.sh --tls` and use
`https://localhost:8750/`.

**Q: Is chat history persisted?**
A: No. Chat/room state is in-memory and ephemeral. Only user accounts persist
(SQLite `USER_DB_PATH`). A room's bounded history is replayed to late joiners
while the room is alive, then discarded when it empties.

**Q: Can I run more than one replica?**
A: Not correctly today — room/occupant/SFU state is per-process. Keep
`replicas: 1` until a shared registry and multi-pod SFU exist.

**Q: `zsh: killed ./start.sh` — what happened?**
A: The OS out-of-memory-killed the frontend build. Free RAM or use
`SKIP_FRONTEND=1 ./start.sh` after `cd frontend && npm run build`.

**Q: Do guests need an account?**
A: No, guests are allowed by default (`ALLOW_GUESTS=true`). Set it to `false` to
require login; then a valid JWT is required and the name comes from the token.

**Q: Where is the audio media carried?**
A: Over WebRTC/SRTP (UDP) to the server SFU — never inside the WebSocket
`Envelope`. Only SDP/ICE signaling uses the WebSocket.

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
