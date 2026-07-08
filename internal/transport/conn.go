package transport

import (
	"errors"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v4"

	"github.com/walterfan/lazy-rabbit-mmuc/internal/domain"
)

// errorCode maps a domain error to a machine-readable code for the client.
func errorCode(err error) string {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return "validation"
	case errors.Is(err, domain.ErrNameTaken):
		return "name_taken"
	case errors.Is(err, domain.ErrUnauthorized):
		return "unauthorized"
	case errors.Is(err, domain.ErrNotOccupant):
		return "not_occupant"
	case errors.Is(err, domain.ErrForbidden):
		return "forbidden"
	default:
		return "error"
	}
}

// handleWS upgrades the connection and runs the per-connection loop.
func (s *Server) handleWS(c *gin.Context) {
	ws, err := s.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	if s.metrics != nil {
		s.metrics.ConnectionsTotal.Inc()
	}
	s.serveConn(ws)
}

// serveConn drives a single WebSocket connection: join handshake, then routing.
// A single writer goroutine owns all socket writes (gorilla forbids concurrent
// writes); the read loop only enqueues envelopes onto out.
func (s *Server) serveConn(ws *websocket.Conn) {
	defer func() { _ = ws.Close() }()

	_ = ws.SetReadDeadline(time.Now().Add(s.cfg.PongWait))
	ws.SetPongHandler(func(string) error {
		return ws.SetReadDeadline(time.Now().Add(s.cfg.PongWait))
	})

	// out is the single outbound channel for this connection. Control replies
	// (roster/error) and, once joined, room broadcasts are both delivered here.
	out := make(chan Envelope, sendBuffer)
	writerDone := make(chan struct{})
	// closeOut guards the single close of out; both the read-loop cleanup and a
	// kick (via the client's disconnect) may trigger it.
	var closeOnce sync.Once
	closeOut := func() { closeOnce.Do(func() { close(out) }) }
	go s.writeLoop(ws, out, writerDone)

	writeErr := func(code, msg string) {
		select {
		case out <- Envelope{Type: TypeError, Code: code, Error: msg}:
		default:
		}
	}

	var (
		joined *client
		h      *hub
	)

	for {
		var env Envelope
		if err := ws.ReadJSON(&env); err != nil {
			break // connection closed or malformed close; exit loop
		}

		switch env.Type {
		case TypeJoin:
			if joined != nil {
				writeErr("already_joined", "already joined a room")
				continue
			}
			// Resolve identity per the guest/auth policy.
			name, authErr := s.resolveIdentity(env)
			if authErr != nil {
				writeErr("unauthorized", authErr.Error())
				continue
			}
			// Room-number rule (6–9 digits) and name.
			if err := s.cfg.Settings.ValidateRoomNumberRule(env.Room); err != nil {
				writeErr(errorCode(err), "invalid room number")
				continue
			}
			if err := s.cfg.Limits.ValidateName(name); err != nil {
				writeErr(errorCode(err), "invalid name")
				continue
			}
			// Password rules: charset/length, plus enforcement on create.
			if err := s.cfg.Settings.ValidatePasswordRule(env.Password); err != nil {
				writeErr(errorCode(err), "invalid password")
				continue
			}
			if s.registry.Get(env.Room) == nil {
				if err := s.cfg.Settings.RequirePassword(env.Password); err != nil {
					writeErr(errorCode(err), "room password required")
					continue
				}
			}
			h = s.getOrCreateHub(env.Room, env.Password)
			// The client's send channel IS this connection's out channel, so
			// all room broadcasts flow through the single writer goroutine.
			// disconnect flushes pending frames (e.g. the kicked notice) then
			// closes out; the writer then closes the socket, unblocking this
			// read loop. Guarded so it can't double-close.
			cl := &client{name: name, send: out, disconnect: closeOut}
			reply := make(chan hubReply, 1)
			h.cmds <- hubCmd{kind: cmdJoin, client: cl, password: env.Password, reply: reply}
			res := <-reply
			if res.err != nil {
				// Keep the connection open so the client can retry.
				writeErr(errorCode(res.err), res.err.Error())
				continue
			}
			joined = cl
			// Replay retained history to the joiner (only) before the roster,
			// so the newcomer sees recent conversation in order.
			out <- Envelope{Type: TypeHistory, Room: env.Room, Messages: res.messages}
			out <- Envelope{Type: TypeRoster, Room: env.Room, Occupants: res.occupants}

		case TypeMessage:
			if joined == nil {
				writeErr("not_joined", "join a room before sending messages")
				continue
			}
			if err := s.cfg.Limits.ValidateBody(env.Body); err != nil {
				writeErr(errorCode(err), "invalid message body")
				continue
			}
			reply := make(chan hubReply, 1)
			h.cmds <- hubCmd{kind: cmdMessage, client: joined, body: env.Body, reply: reply}
			if res := <-reply; res.err != nil {
				writeErr(errorCode(res.err), res.err.Error())
			}

		case TypeLeave:
			if joined != nil {
				s.leave(h, joined)
				joined = nil
			}

		case TypeKick:
			if joined == nil {
				writeErr("not_joined", "join a room before moderating")
				continue
			}
			reply := make(chan hubReply, 1)
			h.cmds <- hubCmd{kind: cmdKick, client: joined, target: env.Nick, reply: reply}
			if res := <-reply; res.err != nil {
				writeErr(errorCode(res.err), res.err.Error())
			}

		case TypeWebRTCOffer, TypeWebRTCAnswer, TypeWebRTCICE:
			// Audio signaling: route to the hub, which drives the SFU and
			// delivers replies (answer, server ICE) back through this same
			// out/writeLoop writer. Signaling before joining is rejected.
			if joined == nil {
				writeErr(CodeNotJoined, "join a room before audio signaling")
				continue
			}
			switch env.Type {
			case TypeWebRTCOffer:
				h.cmds <- hubCmd{kind: cmdWebRTCOffer, client: joined, sdp: env.SDP}
			case TypeWebRTCAnswer:
				h.cmds <- hubCmd{kind: cmdWebRTCAnswer, client: joined, sdp: env.SDP}
			case TypeWebRTCICE:
				ice := webrtc.ICECandidateInit{Candidate: env.Candidate}
				if env.SDPMid != "" {
					mid := env.SDPMid
					ice.SDPMid = &mid
				}
				if env.SDPMLineIndex != nil {
					idx := *env.SDPMLineIndex
					ice.SDPMLineIndex = &idx
				}
				h.cmds <- hubCmd{kind: cmdWebRTCICE, client: joined, ice: &ice}
			}

		default:
			writeErr("unknown_type", "unrecognized message type")
		}
	}

	// Connection closed without an explicit leave: mark the occupant offline
	// (retained in the roster) rather than removing them, then close out
	// (guarded — a kick may have closed it already). Closing out stops the
	// writer goroutine.
	if joined != nil {
		s.disconnect(h, joined)
	}
	closeOut()
	<-writerDone
}

// resolveIdentity applies the guest/auth policy to a join envelope and returns
// the occupant name to use. When a token is present it is verified and its
// username wins. When guests are disabled a valid token is required.
func (s *Server) resolveIdentity(env Envelope) (string, error) {
	if env.Token != "" && s.auth != nil {
		name, err := s.auth.Verify(env.Token)
		if err != nil {
			return "", errors.New("invalid token")
		}
		return name, nil
	}
	if !s.cfg.Settings.AllowGuests {
		return "", errors.New("login required")
	}
	return env.Nick, nil
}

// leave asks the hub to remove the client (explicit leave).
func (s *Server) leave(h *hub, cl *client) {
	reply := make(chan hubReply, 1)
	h.cmds <- hubCmd{kind: cmdLeave, client: cl, reply: reply}
	<-reply
}

// disconnect asks the hub to mark the client's occupant offline (connection
// lost, no explicit leave), keeping the occupant in the roster.
func (s *Server) disconnect(h *hub, cl *client) {
	reply := make(chan hubReply, 1)
	h.cmds <- hubCmd{kind: cmdDisconnect, client: cl, reply: reply}
	<-reply
}

// writeLoop pumps envelopes from out to the socket and sends periodic pings.
// It exits when out is closed.
func (s *Server) writeLoop(ws *websocket.Conn, out chan Envelope, done chan struct{}) {
	ticker := time.NewTicker(s.cfg.PingInterval)
	defer func() {
		ticker.Stop()
		close(done)
	}()
	for {
		select {
		case env, ok := <-out:
			if !ok {
				// out closed (normal exit or kick): flush a close frame and
				// close the socket so the read loop unblocks.
				_ = ws.WriteMessage(websocket.CloseMessage, []byte{})
				_ = ws.Close()
				return
			}
			if err := ws.WriteJSON(env); err != nil {
				return
			}
		case <-ticker.C:
			if err := ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)); err != nil {
				return
			}
		}
	}
}
