package transport

import (
	"time"

	"github.com/pion/webrtc/v4"

	"github.com/walterfan/lazy-rabbit-mmuc/internal/domain"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/metrics"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/sfu"
)

// sendBuffer is the per-connection outbound buffer size. On overflow the hub
// drops the slow client (backpressure policy).
const sendBuffer = 64

// client is a connected occupant as seen by the hub.
type client struct {
	name string
	send chan Envelope
	// disconnect closes the underlying socket so the owning read loop exits.
	// Set by serveConn; used by the hub to force-disconnect a kicked occupant.
	disconnect func()
}

// hubCmd is a command sent to a room hub goroutine.
type hubCmd struct {
	kind     cmdKind
	client   *client
	password string
	body     string
	target   string // for cmdKick: name of the occupant to remove
	reply    chan hubReply
	// WebRTC signaling payload (for cmdWebRTC* and internal bridged callbacks).
	name string // occupant the signal is about / addressed to
	sdp  string
	ice  *webrtc.ICECandidateInit
}

type cmdKind int

const (
	cmdJoin cmdKind = iota
	cmdLeave
	cmdDisconnect
	cmdMessage
	cmdKick
	// Client -> server signaling (from the connection read loop).
	cmdWebRTCOffer
	cmdWebRTCAnswer
	cmdWebRTCICE
	// Internal: Pion callbacks bridged back onto the hub goroutine.
	cmdSignalICE    // server ICE candidate to deliver to an occupant
	cmdSignalOffer  // server renegotiation offer to deliver to an occupant
	cmdAudioStarted // occupant started publishing an audio track
	cmdAudioStopped // occupant's audio track forwarding stopped
	cmdVideoStarted // occupant started publishing a video track
	cmdVideoStopped // occupant's video track forwarding stopped
)

// hubReply carries the outcome of a command back to the caller.
type hubReply struct {
	err       error
	occupants []OccupantView
	messages  []MessageView // retained history replayed to a joiner
	empty     bool          // room became empty after this command
}

// hub owns a single domain.Room and serializes all access via one goroutine.
type hub struct {
	room    *domain.Room
	clients map[string]*client
	cmds    chan hubCmd
	metrics *metrics.Metrics
	onEmpty func(number string)
	now     func() time.Time
	// sfu is the per-room audio SFU; nil when audio is disabled.
	sfu *sfu.RoomSFU
	// publishing tracks which occupants currently publish audio.
	publishing map[string]bool
	// publishingVideo tracks which occupants currently publish video.
	publishingVideo map[string]bool
}

func newHub(room *domain.Room, m *metrics.Metrics, onEmpty func(string), sfuAPI *sfu.API) *hub {
	h := &hub{
		room:            room,
		clients:         make(map[string]*client),
		cmds:            make(chan hubCmd, 32),
		metrics:         m,
		onEmpty:         onEmpty,
		now:             time.Now,
		publishing:      make(map[string]bool),
		publishingVideo: make(map[string]bool),
	}
	if sfuAPI != nil {
		// Pion callbacks run on Pion goroutines; bridge them onto the hub
		// goroutine by posting commands to h.cmds (never touch hub state or the
		// socket directly).
		h.sfu = sfuAPI.NewRoom(sfu.Callbacks{
			OnICECandidate: func(occ string, c webrtc.ICECandidateInit) {
				cc := c
				h.post(hubCmd{kind: cmdSignalICE, name: occ, ice: &cc})
			},
			OnRenegotiate: func(occ, offerSDP string) {
				h.post(hubCmd{kind: cmdSignalOffer, name: occ, sdp: offerSDP})
			},
			OnTrackPublished: func(occ string, kind webrtc.RTPCodecType) {
				if kind == webrtc.RTPCodecTypeVideo {
					h.post(hubCmd{kind: cmdVideoStarted, name: occ})
				} else {
					h.post(hubCmd{kind: cmdAudioStarted, name: occ})
				}
			},
			OnTrackUnpublished: func(occ string, kind webrtc.RTPCodecType) {
				if kind == webrtc.RTPCodecTypeVideo {
					h.post(hubCmd{kind: cmdVideoStopped, name: occ})
				} else {
					h.post(hubCmd{kind: cmdAudioStopped, name: occ})
				}
			},
			OnForward: func(kind webrtc.RTPCodecType) {
				if m == nil {
					return
				}
				if kind == webrtc.RTPCodecTypeVideo {
					m.VideoForwarded.Inc()
				} else {
					m.AudioForwarded.Inc()
				}
			},
		})
	}
	return h
}

// post enqueues a command onto the hub without blocking the caller
// (Pion callback goroutines must not block on a full channel).
func (h *hub) post(cmd hubCmd) {
	select {
	case h.cmds <- cmd:
	default:
		go func() { h.cmds <- cmd }()
	}
}

// run is the hub's single goroutine. It exits when the room becomes empty
// after a leave, giving every goroutine a clear exit path.
func (h *hub) run() {
	for cmd := range h.cmds {
		switch cmd.kind {
		case cmdJoin:
			h.handleJoin(cmd)
		case cmdLeave:
			h.handleLeave(cmd)
			if len(h.clients) == 0 {
				if h.onEmpty != nil {
					h.onEmpty(h.room.Number)
				}
				return
			}
		case cmdDisconnect:
			h.handleDisconnect(cmd)
			if len(h.clients) == 0 {
				if h.onEmpty != nil {
					h.onEmpty(h.room.Number)
				}
				return
			}
		case cmdMessage:
			h.handleMessage(cmd)
		case cmdKick:
			h.handleKick(cmd)
			if len(h.clients) == 0 {
				if h.onEmpty != nil {
					h.onEmpty(h.room.Number)
				}
				return
			}
		case cmdWebRTCOffer:
			h.handleWebRTCOffer(cmd)
		case cmdWebRTCAnswer:
			h.handleWebRTCAnswer(cmd)
		case cmdWebRTCICE:
			h.handleWebRTCICE(cmd)
		case cmdSignalICE:
			h.handleSignalICE(cmd)
		case cmdSignalOffer:
			h.handleSignalOffer(cmd)
		case cmdAudioStarted:
			h.handleAudioStarted(cmd)
		case cmdAudioStopped:
			h.handleAudioStopped(cmd)
		case cmdVideoStarted:
			h.handleVideoStarted(cmd)
		case cmdVideoStopped:
			h.handleVideoStopped(cmd)
		}
	}
}

func (h *hub) handleJoin(cmd hubCmd) {
	occ, err := h.room.Join(cmd.client.name, cmd.password)
	if err != nil {
		cmd.reply <- hubReply{err: err}
		return
	}
	h.clients[cmd.client.name] = cmd.client
	if h.metrics != nil {
		h.metrics.OccupantsConnected.Inc()
		h.metrics.PresenceTransitions.Inc()
	}
	// Notify existing occupants that this client joined (with role + presence
	// so clients can render an accurate roster indicator).
	h.broadcastExcept(cmd.client.name, Envelope{
		Type:     TypePresence,
		Room:     h.room.Number,
		Nick:     occ.Name,
		Action:   PresenceJoined,
		Reason:   ReasonJoined,
		Role:     string(occ.Role),
		Presence: PresenceStateOnline,
		TS:       h.now(),
	})
	cmd.reply <- hubReply{occupants: h.occupantViews(), messages: h.historyViews()}
}

func (h *hub) handleLeave(cmd hubCmd) {
	name := cmd.client.name
	if _, ok := h.clients[name]; !ok {
		if cmd.reply != nil {
			cmd.reply <- hubReply{}
		}
		return
	}
	h.room.Leave(name)
	delete(h.clients, name)
	h.teardownAudio(name)
	// Note: the connection's read loop owns closing cmd.client.send exactly
	// once. The hub only unregisters the client here.
	if h.metrics != nil {
		h.metrics.OccupantsConnected.Dec()
		h.metrics.PresenceTransitions.Inc()
	}
	h.broadcastAll(Envelope{
		Type:   TypePresence,
		Room:   h.room.Number,
		Nick:   name,
		Action: PresenceLeft,
		Reason: ReasonLeft,
		TS:     h.now(),
	})
	if cmd.reply != nil {
		cmd.reply <- hubReply{empty: len(h.clients) == 0}
	}
}

// handleDisconnect handles a lost connection (no explicit leave). The occupant
// is marked offline but retained in the roster; the live client is removed so
// room teardown is based on live connections. A presence event with reason
// "disconnected" and the offline state is broadcast to remaining clients.
func (h *hub) handleDisconnect(cmd hubCmd) {
	name := cmd.client.name
	if _, ok := h.clients[name]; !ok {
		if cmd.reply != nil {
			cmd.reply <- hubReply{}
		}
		return
	}
	transitioned := h.room.MarkOffline(name)
	delete(h.clients, name)
	h.teardownAudio(name)
	if h.metrics != nil {
		h.metrics.OccupantsConnected.Dec()
		if transitioned {
			h.metrics.PresenceTransitions.Inc()
		}
	}
	h.broadcastAll(Envelope{
		Type:     TypePresence,
		Room:     h.room.Number,
		Nick:     name,
		Action:   PresenceLeft,
		Reason:   ReasonDisconnected,
		Presence: PresenceStateOffline,
		TS:       h.now(),
	})
	if cmd.reply != nil {
		cmd.reply <- hubReply{empty: len(h.clients) == 0}
	}
}

func (h *hub) handleMessage(cmd hubCmd) {
	msg, err := h.room.NewMessage(cmd.client.name, cmd.body)
	if err != nil {
		cmd.reply <- hubReply{err: err}
		return
	}
	env := Envelope{
		Type: TypeMessage,
		Room: msg.Room,
		Nick: msg.Sender,
		Body: msg.Body,
		Seq:  msg.Seq,
		TS:   msg.TS,
	}
	h.broadcastAll(env)
	if h.metrics != nil {
		h.metrics.MessagesBroadcast.Inc()
		h.metrics.HistorySize.Set(float64(len(h.room.History())))
	}
	cmd.reply <- hubReply{}
}

// handleKick removes a target occupant at the request of the room owner.
func (h *hub) handleKick(cmd hubCmd) {
	requester := cmd.client.name
	target := cmd.target

	if !h.room.IsOwner(requester) {
		cmd.reply <- hubReply{err: domain.ErrForbidden}
		return
	}
	if target == requester {
		cmd.reply <- hubReply{err: domain.ErrValidation}
		return
	}
	tc, ok := h.clients[target]
	if !ok {
		cmd.reply <- hubReply{err: domain.ErrNotOccupant}
		return
	}

	// Notify the target it was kicked (best-effort through its writer).
	select {
	case tc.send <- Envelope{Type: TypeKicked, Room: h.room.Number, Nick: target}:
	default:
	}

	// Remove from room + hub, then broadcast the presence change.
	h.room.Leave(target)
	delete(h.clients, target)
	h.teardownAudio(target)
	if h.metrics != nil {
		h.metrics.OccupantsConnected.Dec()
		h.metrics.PresenceTransitions.Inc()
	}
	h.broadcastAll(Envelope{
		Type:   TypePresence,
		Room:   h.room.Number,
		Nick:   target,
		Action: PresenceLeft,
		Reason: ReasonKicked,
		TS:     h.now(),
	})

	// Force-close the target's socket so its read loop exits and cleans up.
	if tc.disconnect != nil {
		tc.disconnect()
	}

	cmd.reply <- hubReply{}
}

// --- WebRTC audio signaling (all on the single hub goroutine) ---

// handleWebRTCOffer processes a client's SDP offer to publish audio.
func (h *hub) handleWebRTCOffer(cmd hubCmd) {
	name := cmd.client.name
	if h.sfu == nil {
		h.deliverTo(name, Envelope{Type: TypeError, Code: CodeNotImplemented, Error: "audio not enabled"})
		return
	}
	answer, err := h.sfu.HandleOffer(name, cmd.sdp)
	if err != nil {
		if h.metrics != nil {
			h.metrics.AudioNegotiations.WithLabelValues("failure").Inc()
		}
		h.deliverTo(name, Envelope{Type: TypeError, Code: CodeWebRTCFailed, Error: err.Error()})
		return
	}
	if h.metrics != nil {
		h.metrics.AudioNegotiations.WithLabelValues("success").Inc()
	}
	h.deliverTo(name, Envelope{Type: TypeWebRTCAnswer, Room: h.room.Number, SDP: answer})
}

// handleWebRTCAnswer applies a client's answer to a server renegotiation offer.
func (h *hub) handleWebRTCAnswer(cmd hubCmd) {
	if h.sfu == nil {
		return
	}
	_ = h.sfu.HandleAnswer(cmd.client.name, cmd.sdp)
}

// handleWebRTCICE applies a client's ICE candidate.
func (h *hub) handleWebRTCICE(cmd hubCmd) {
	if h.sfu == nil || cmd.ice == nil {
		return
	}
	_ = h.sfu.AddICECandidate(cmd.client.name, *cmd.ice)
}

// handleSignalICE relays a server-produced ICE candidate to the occupant.
func (h *hub) handleSignalICE(cmd hubCmd) {
	if cmd.ice == nil {
		return
	}
	env := Envelope{Type: TypeWebRTCICE, Room: h.room.Number, Candidate: cmd.ice.Candidate}
	if cmd.ice.SDPMid != nil {
		env.SDPMid = *cmd.ice.SDPMid
	}
	if cmd.ice.SDPMLineIndex != nil {
		idx := *cmd.ice.SDPMLineIndex
		env.SDPMLineIndex = &idx
	}
	h.deliverTo(cmd.name, env)
}

// handleSignalOffer relays a server renegotiation offer to the occupant.
func (h *hub) handleSignalOffer(cmd hubCmd) {
	h.deliverTo(cmd.name, Envelope{Type: TypeWebRTCOffer, Room: h.room.Number, SDP: cmd.sdp})
}

// handleAudioStarted marks an occupant as publishing and notifies the room.
func (h *hub) handleAudioStarted(cmd hubCmd) {
	if h.publishing[cmd.name] {
		return
	}
	h.publishing[cmd.name] = true
	if h.metrics != nil {
		h.metrics.AudioPublishers.Inc()
	}
	h.broadcastAll(Envelope{
		Type:   TypePresence,
		Room:   h.room.Number,
		Nick:   cmd.name,
		Action: PresenceAudioOn,
		Reason: PresenceAudioOn,
		TS:     h.now(),
	})
}

// handleAudioStopped clears an occupant's publishing state and notifies the room.
func (h *hub) handleAudioStopped(cmd hubCmd) {
	if !h.publishing[cmd.name] {
		return
	}
	delete(h.publishing, cmd.name)
	if h.metrics != nil {
		h.metrics.AudioPublishers.Dec()
	}
	h.broadcastAll(Envelope{
		Type:   TypePresence,
		Room:   h.room.Number,
		Nick:   cmd.name,
		Action: PresenceAudioOff,
		Reason: PresenceAudioOff,
		TS:     h.now(),
	})
}

// handleVideoStarted marks an occupant as publishing video and notifies the room.
func (h *hub) handleVideoStarted(cmd hubCmd) {
	if h.publishingVideo[cmd.name] {
		return
	}
	h.publishingVideo[cmd.name] = true
	if h.metrics != nil {
		h.metrics.VideoPublishers.Inc()
	}
	h.broadcastAll(Envelope{
		Type:   TypePresence,
		Room:   h.room.Number,
		Nick:   cmd.name,
		Action: PresenceVideoOn,
		Reason: PresenceVideoOn,
		TS:     h.now(),
	})
}

// handleVideoStopped clears an occupant's video publishing state and notifies the room.
func (h *hub) handleVideoStopped(cmd hubCmd) {
	if !h.publishingVideo[cmd.name] {
		return
	}
	delete(h.publishingVideo, cmd.name)
	if h.metrics != nil {
		h.metrics.VideoPublishers.Dec()
	}
	h.broadcastAll(Envelope{
		Type:   TypePresence,
		Room:   h.room.Number,
		Nick:   cmd.name,
		Action: PresenceVideoOff,
		Reason: PresenceVideoOff,
		TS:     h.now(),
	})
}

// teardownAudio closes an occupant's peer connection and clears audio+video
// publishing state. Idempotent — safe when the occupant never published.
func (h *hub) teardownAudio(name string) {
	if h.sfu != nil {
		h.sfu.Close(name)
	}
	if h.publishing[name] {
		delete(h.publishing, name)
		if h.metrics != nil {
			h.metrics.AudioPublishers.Dec()
		}
		h.broadcastAll(Envelope{
			Type:   TypePresence,
			Room:   h.room.Number,
			Nick:   name,
			Action: PresenceAudioOff,
			Reason: PresenceAudioOff,
			TS:     h.now(),
		})
	}
	if h.publishingVideo[name] {
		delete(h.publishingVideo, name)
		if h.metrics != nil {
			h.metrics.VideoPublishers.Dec()
		}
		h.broadcastAll(Envelope{
			Type:   TypePresence,
			Room:   h.room.Number,
			Nick:   name,
			Action: PresenceVideoOff,
			Reason: PresenceVideoOff,
			TS:     h.now(),
		})
	}
}

// deliverTo sends env to a single named client (peer-targeted signaling).
func (h *hub) deliverTo(name string, env Envelope) {
	if c, ok := h.clients[name]; ok {
		h.deliver(name, c, env)
	}
}

// broadcastAll sends env to every client, dropping clients whose buffer is full.
func (h *hub) broadcastAll(env Envelope) {
	for name, c := range h.clients {
		h.deliver(name, c, env)
	}
}

func (h *hub) broadcastExcept(exclude string, env Envelope) {
	for name, c := range h.clients {
		if name == exclude {
			continue
		}
		h.deliver(name, c, env)
	}
}

func (h *hub) deliver(name string, c *client, env Envelope) {
	select {
	case c.send <- env:
	default:
		// Slow client: drop it from the room to protect the hub (backpressure
		// policy). The connection's read loop will notice the socket error and
		// close the channel; the hub only unregisters here.
		h.room.Leave(name)
		delete(h.clients, name)
		if h.metrics != nil {
			h.metrics.OccupantsConnected.Dec()
		}
	}
}

func (h *hub) occupantViews() []OccupantView {
	occs := h.room.Occupants()
	out := make([]OccupantView, 0, len(occs))
	for _, o := range occs {
		out = append(out, OccupantView{
			Name:            o.Name,
			Role:            string(o.Role),
			Presence:        string(o.Presence),
			Publishing:      h.publishing[o.Name],
			PublishingVideo: h.publishingVideo[o.Name],
		})
	}
	return out
}

// historyViews returns the room's retained messages as wire views in ascending
// sequence order, and updates the history-size gauge.
func (h *hub) historyViews() []MessageView {
	hist := h.room.History()
	if h.metrics != nil {
		h.metrics.HistorySize.Set(float64(len(hist)))
	}
	out := make([]MessageView, 0, len(hist))
	for _, m := range hist {
		out = append(out, MessageView{
			Seq:  m.Seq,
			Nick: m.Sender,
			Body: m.Body,
			TS:   m.TS,
		})
	}
	return out
}
