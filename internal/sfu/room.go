package sfu

import (
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4"
)

// Callbacks are hooks the SFU invokes on Pion-managed goroutines. The transport
// hub supplies these and is responsible for bridging them onto its own single
// goroutine (e.g. by posting to a channel). All callbacks are optional.
type Callbacks struct {
	// OnICECandidate fires when the server produces a local ICE candidate for
	// the named occupant. The candidate must be relayed to that occupant.
	OnICECandidate func(occupant string, c webrtc.ICECandidateInit)
	// OnConnected fires when the occupant's peer connection becomes connected
	// (i.e. the occupant is publishing audio).
	OnConnected func(occupant string)
	// OnClosed fires when the occupant's peer connection is closed/failed.
	OnClosed func(occupant string)
	// OnRenegotiate fires when the server needs an existing occupant to accept
	// a new offer (e.g. a new publisher's track was added). The offer must be
	// delivered to that occupant, who answers via HandleAnswer.
	OnRenegotiate func(occupant string, offerSDP string)
	// OnForward fires each time a media packet is forwarded to a subscriber,
	// for metrics. May be nil.
	OnForward func()
}

// peerState holds one occupant's server-side peer connection, the local track
// that carries their published audio to subscribers, and bookkeeping.
type peerState struct {
	name  string
	pc    *webrtc.PeerConnection
	local *webrtc.TrackLocalStaticRTP // forwards this occupant's audio to others
	// senders maps a subscriber occupant name to the RTPSender created when we
	// added this peer's local track to that subscriber's connection.
	senders map[string]*webrtc.RTPSender
}

// RoomSFU is the per-room selective forwarding unit. It owns one peer
// connection per occupant and forwards each publisher's audio to the others.
// It is safe for concurrent use.
type RoomSFU struct {
	api *API
	cb  Callbacks

	mu    sync.Mutex
	peers map[string]*peerState
}

// NewRoom creates an empty room SFU.
func (a *API) NewRoom(cb Callbacks) *RoomSFU {
	return &RoomSFU{
		api:   a,
		cb:    cb,
		peers: make(map[string]*peerState),
	}
}

// HandleOffer processes an occupant's SDP offer: it creates (or reuses) that
// occupant's peer connection, wires callbacks, subscribes the occupant to every
// existing publisher, and returns the SDP answer. The inbound audio track is
// accepted asynchronously via OnTrack and then fanned out to other occupants.
func (r *RoomSFU) HandleOffer(occupant, offerSDP string) (string, error) {
	answerSDP, renegotiate, err := r.handleOfferLocked(occupant, offerSDP)
	if err != nil {
		return "", err
	}
	// Emit renegotiation offers WITHOUT holding r.mu: the OnRenegotiate callback
	// may synchronously call back into the SFU (e.g. HandleAnswer).
	for _, name := range renegotiate {
		r.renegotiate(name)
	}
	return answerSDP, nil
}

func (r *RoomSFU) handleOfferLocked(occupant, offerSDP string) (string, []string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.peers[occupant]; exists {
		// One publish per occupant; close the stale one before renegotiating.
		r.closeLocked(occupant)
	}

	pc, err := r.api.api.NewPeerConnection(r.api.configuration())
	if err != nil {
		return "", nil, fmt.Errorf("new peer connection: %w", err)
	}

	// A local track that carries this occupant's audio to subscribers.
	local, err := webrtc.NewTrackLocalStaticRTP(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus},
		"audio", "sfu-"+occupant,
	)
	if err != nil {
		_ = pc.Close()
		return "", nil, fmt.Errorf("new local track: %w", err)
	}

	ps := &peerState{name: occupant, pc: pc, local: local, senders: make(map[string]*webrtc.RTPSender)}
	r.peers[occupant] = ps

	// Server ICE candidates are relayed to this occupant.
	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		if r.cb.OnICECandidate != nil {
			r.cb.OnICECandidate(occupant, c.ToJSON())
		}
	})

	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		switch s {
		case webrtc.PeerConnectionStateConnected:
			if r.cb.OnConnected != nil {
				r.cb.OnConnected(occupant)
			}
		case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
			if r.cb.OnClosed != nil {
				r.cb.OnClosed(occupant)
			}
		}
	})

	// Inbound audio: read RTP and write it to the local forwarding track.
	pc.OnTrack(func(remote *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		r.pump(occupant, remote, local)
	})

	// Subscribe this new occupant to every existing publisher, and subscribe
	// every existing occupant to this new publisher. Adding a track to an
	// already-established peer requires renegotiation (collected below).
	var renegotiate []string
	for otherName, other := range r.peers {
		if otherName == occupant {
			continue
		}
		// existing publisher -> this occupant (part of this offer, no reneg)
		if sender, err := pc.AddTrack(other.local); err == nil {
			ps.senders[otherName] = sender
			drainRTCP(sender)
		}
		// this occupant -> existing subscriber (needs renegotiation)
		if sender, err := other.pc.AddTrack(local); err == nil {
			other.senders[occupant] = sender
			drainRTCP(sender)
			renegotiate = append(renegotiate, otherName)
		}
	}

	if err := pc.SetRemoteDescription(webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer, SDP: offerSDP,
	}); err != nil {
		r.closeLocked(occupant)
		return "", nil, fmt.Errorf("set remote description: %w", err)
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		r.closeLocked(occupant)
		return "", nil, fmt.Errorf("create answer: %w", err)
	}
	if err := pc.SetLocalDescription(answer); err != nil {
		r.closeLocked(occupant)
		return "", nil, fmt.Errorf("set local description: %w", err)
	}
	return answer.SDP, renegotiate, nil
}

// renegotiate creates a fresh offer for an existing peer and emits it via
// OnRenegotiate. Must be called WITHOUT r.mu held (the callback may call back
// into the SFU).
func (r *RoomSFU) renegotiate(occupant string) {
	r.mu.Lock()
	ps, ok := r.peers[occupant]
	cb := r.cb.OnRenegotiate
	if !ok || cb == nil {
		r.mu.Unlock()
		return
	}
	offer, err := ps.pc.CreateOffer(nil)
	if err != nil {
		r.mu.Unlock()
		return
	}
	if err := ps.pc.SetLocalDescription(offer); err != nil {
		r.mu.Unlock()
		return
	}
	r.mu.Unlock()
	cb(occupant, offer.SDP)
}

// HandleAnswer applies an occupant's SDP answer to a server-initiated
// renegotiation offer.
func (r *RoomSFU) HandleAnswer(occupant, answerSDP string) error {
	r.mu.Lock()
	ps, ok := r.peers[occupant]
	r.mu.Unlock()
	if !ok {
		return errors.New("no peer connection for occupant")
	}
	return ps.pc.SetRemoteDescription(webrtc.SessionDescription{
		Type: webrtc.SDPTypeAnswer, SDP: answerSDP,
	})
}

// AddICECandidate applies a remote ICE candidate for an occupant.
func (r *RoomSFU) AddICECandidate(occupant string, c webrtc.ICECandidateInit) error {
	r.mu.Lock()
	ps, ok := r.peers[occupant]
	r.mu.Unlock()
	if !ok {
		return errors.New("no peer connection for occupant")
	}
	return ps.pc.AddICECandidate(c)
}

// Close tears down an occupant's peer connection and removes their forwarded
// track from every other subscriber.
func (r *RoomSFU) Close(occupant string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closeLocked(occupant)
}

// CloseAll releases every peer connection in the room.
func (r *RoomSFU) CloseAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for name := range r.peers {
		r.closeLocked(name)
	}
}

// Publishers returns the names of occupants with an active peer connection.
func (r *RoomSFU) Publishers() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.peers))
	for name := range r.peers {
		out = append(out, name)
	}
	return out
}

// closeLocked must be called with r.mu held.
func (r *RoomSFU) closeLocked(occupant string) {
	ps, ok := r.peers[occupant]
	if !ok {
		return
	}
	delete(r.peers, occupant)
	// Remove this occupant's forwarded track from every other subscriber.
	for otherName, other := range r.peers {
		if sender, ok := other.senders[occupant]; ok {
			_ = other.pc.RemoveTrack(sender)
			delete(other.senders, occupant)
		}
		_ = otherName
	}
	_ = ps.pc.Close()
}

// pump copies RTP packets from a remote (published) track to the occupant's
// local forwarding track. It runs on a Pion-managed goroutine and exits when
// the remote track ends.
func (r *RoomSFU) pump(occupant string, remote *webrtc.TrackRemote, local *webrtc.TrackLocalStaticRTP) {
	pkt := &rtp.Packet{}
	buf := make([]byte, 1500)
	for {
		n, _, readErr := remote.Read(buf)
		if readErr != nil {
			return
		}
		if err := pkt.Unmarshal(buf[:n]); err != nil {
			continue
		}
		if err := local.WriteRTP(pkt); err != nil {
			if errors.Is(err, io.ErrClosedPipe) {
				return
			}
			// Transient write error to a subscriber; keep forwarding.
			continue
		}
		if r.cb.OnForward != nil {
			r.cb.OnForward()
		}
	}
}

// drainRTCP reads and discards RTCP from a sender so interceptors work; it exits
// when the sender is closed.
func drainRTCP(sender *webrtc.RTPSender) {
	go func() {
		buf := make([]byte, 1500)
		for {
			if _, _, err := sender.Read(buf); err != nil {
				return
			}
		}
	}()
}
