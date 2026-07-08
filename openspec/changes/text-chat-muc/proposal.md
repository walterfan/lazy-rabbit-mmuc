## Why

There is no lightweight, self-hostable multi-user chat room that combines XMPP-MUC-style room semantics with modern WebRTC transport for real-time text and (later) audio. Existing options are either heavy (full XMPP servers) or SaaS-locked. We want a simple, greenfield service that delivers group text chat first, then layers audio talk on the same room model, using a modern Go + Vue stack that is easy to run and reason about.

## What Changes

- Introduce a Go (Gin) backend that manages chat rooms (MUC-style: join, leave, occupants, nickname, roles) and relays messages between occupants.
- Introduce a WebSocket-based signaling and text-message transport so occupants in a room exchange text messages in real time.
- Introduce a Vue 3 + Vite + Tailwind CSS frontend with a simple entry screen where a user types a **room number** and a nickname to create/join a room, then a chat screen showing the occupant list and text messages.
- Define a room and message data model and protocol (message envelope, presence, membership) inspired by XMPP MUC but simplified.
- Establish observability from day one: emit metrics (rooms active, occupants, messages/sec, WS connections) to drive Metrics-Driven Development.
- Lay groundwork for a later phase: WebRTC (Pion) audio talk within the same rooms, using the existing signaling channel to negotiate peer connections. (Audio is explicitly a follow-up phase; this change delivers text chat.)

## Capabilities

### New Capabilities
- `chat-room`: Room lifecycle and MUC-style membership — room identified by a room number, create/join/leave a room, occupant list, nicknames, roles, presence broadcast.
- `chat-ui`: Frontend flow — an entry screen to input a room number and nickname (create/join in one action) and a chat screen showing occupants and messages.
- `text-messaging`: Real-time text message exchange within a room — send, broadcast to occupants, ordering, and delivery over WebSocket.
- `realtime-signaling`: WebSocket transport and protocol envelope carrying presence, text, and (future) WebRTC negotiation messages between client and server.
- `chat-observability`: Metrics instrumentation for rooms, occupants, messages, and connections to support Metrics-Driven Development.

### Modified Capabilities
<!-- None — greenfield project, no existing specs. -->

## Impact

- New backend service: Go modules using Gin (HTTP/WebSocket) and Pion (reserved for the future audio phase).
- New frontend app: Vue 3, Vite, Tailwind CSS.
- New protocol/contract: JSON message envelope over WebSocket for presence and text.
- New dependency footprint: `gin-gonic/gin`, `gorilla/websocket` (or Gin-native WS), `pion/webrtc` (future phase), Prometheus client for metrics.
- No existing code affected (greenfield repository).
