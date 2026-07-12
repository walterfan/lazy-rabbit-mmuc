package transport

import (
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

// wsClient serializes all writes to one WebSocket connection, mirroring the
// server's single-writer rule (gorilla forbids concurrent writes).
type wsClient struct {
	c  *websocket.Conn
	mu sync.Mutex
}

func (w *wsClient) write(env Envelope) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.c.WriteJSON(env)
}

// audioNegotiate joins a room over an existing WS connection and drives a full
// client->SFU offer/answer + trickle-ICE handshake, returning the client PC.
// The caller must have already sent the join and read history+roster.
func audioNegotiate(t *testing.T, wc *wsClient, name string) *webrtc.PeerConnection {
	t.Helper()
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("client pc: %v", err)
	}

	// Trickle client ICE candidates to the server (serialized via wsClient).
	pc.OnICECandidate(func(cand *webrtc.ICECandidate) {
		if cand == nil {
			return
		}
		j := cand.ToJSON()
		env := Envelope{Type: TypeWebRTCICE, Candidate: j.Candidate}
		if j.SDPMid != nil {
			env.SDPMid = *j.SDPMid
		}
		if j.SDPMLineIndex != nil {
			idx := *j.SDPMLineIndex
			env.SDPMLineIndex = &idx
		}
		_ = wc.write(env)
	})

	track, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus}, "audio", "pub-"+name)
	if err != nil {
		t.Fatalf("client track: %v", err)
	}
	if _, err := pc.AddTrack(track); err != nil {
		t.Fatalf("client AddTrack: %v", err)
	}
	go func() {
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for range tick.C {
			if err := track.WriteSample(media.Sample{Data: []byte{0xf8, 0xff, 0xfe}, Duration: 20 * time.Millisecond}); err != nil {
				return
			}
		}
	}()

	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatalf("CreateOffer: %v", err)
	}
	if err := pc.SetLocalDescription(offer); err != nil {
		t.Fatalf("SetLocalDescription: %v", err)
	}
	_ = wc.write(Envelope{Type: TypeWebRTCOffer, SDP: offer.SDP})
	return pc
}

// pumpSignaling reads from the WS and applies answer/ICE/offer to the client PC
// until the context deadline. Returns when the socket closes.
// pumpSignaling owns ALL reads on the connection: it applies signaling
// envelopes to the client PC and forwards any other envelope (message,
// presence, ...) to the returned channel for the test to assert on. This keeps
// reads single-owner (no concurrent reads on one gorilla conn).
func pumpSignaling(t *testing.T, wc *wsClient, pc *webrtc.PeerConnection, done <-chan struct{}) <-chan Envelope {
	t.Helper()
	c := wc.c
	other := make(chan Envelope, 64)
	go func() {
		defer close(other)
		for {
			select {
			case <-done:
				return
			default:
			}
			_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
			var env Envelope
			if err := c.ReadJSON(&env); err != nil {
				return
			}
			switch env.Type {
			case TypeWebRTCAnswer:
				_ = pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: env.SDP})
			case TypeWebRTCOffer:
				// Server renegotiation offer: answer it.
				if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: env.SDP}); err == nil {
					if ans, err := pc.CreateAnswer(nil); err == nil {
						_ = pc.SetLocalDescription(ans)
						_ = wc.write(Envelope{Type: TypeWebRTCAnswer, SDP: ans.SDP})
					}
				}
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
				_ = pc.AddICECandidate(ice)
			default:
				select {
				case other <- env:
				case <-done:
					return
				}
			}
		}
	}()
	return other
}

// awaitEnv reads from a pumped channel until an envelope matches the predicate.
func awaitEnv(t *testing.T, ch <-chan Envelope, match func(Envelope) bool) bool {
	t.Helper()
	timeout := time.After(10 * time.Second)
	for {
		select {
		case env, ok := <-ch:
			if !ok {
				return false
			}
			if match(env) {
				return true
			}
		case <-timeout:
			return false
		}
	}
}

func waitConnected(t *testing.T, pc *webrtc.PeerConnection) bool {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if pc.ConnectionState() == webrtc.PeerConnectionStateConnected {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

// Full negotiation: a joined occupant publishes audio and the server-side peer
// connection reaches connected.
func TestAudioNegotiationConnects(t *testing.T) {
	ts, _ := newTestServer(t)
	alice := dial(t, ts)
	send(t, alice, Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readType(t, alice, TypeHistory)
	readType(t, alice, TypeRoster)

	wc := &wsClient{c: alice}
	pc := audioNegotiate(t, wc, "alice")
	done := make(chan struct{})
	defer close(done)
	defer func() { _ = pc.Close() }()
	pumpSignaling(t, wc, pc, done)

	if !waitConnected(t, pc) {
		t.Fatalf("client peer connection did not reach connected, state=%s", pc.ConnectionState())
	}
}

// Text keeps flowing during and after audio negotiation.
func TestTextFlowsDuringAudio(t *testing.T) {
	ts, _ := newTestServer(t)
	alice := dial(t, ts)
	send(t, alice, Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readType(t, alice, TypeHistory)
	readType(t, alice, TypeRoster)

	// Alice starts audio; the pump owns alice's reads and forwards non-signaling
	// envelopes (like the incoming message) to aliceCh.
	wc := &wsClient{c: alice}
	pc := audioNegotiate(t, wc, "alice")
	done := make(chan struct{})
	defer close(done)
	defer func() { _ = pc.Close() }()
	aliceCh := pumpSignaling(t, wc, pc, done)

	// Bob joins to send a message.
	bob := dial(t, ts)
	send(t, bob, Envelope{Type: TypeJoin, Room: "123456", Nick: "bob"})
	readType(t, bob, TypeHistory)
	readType(t, bob, TypeRoster)

	// Bob sends a message; alice must still receive it (text unaffected).
	send(t, bob, Envelope{Type: TypeMessage, Body: "hello during audio"})
	if !awaitEnv(t, aliceCh, func(e Envelope) bool {
		return e.Type == TypeMessage && e.Body == "hello during audio"
	}) {
		t.Fatalf("alice did not receive text during audio")
	}
}

// Peer-connection teardown on explicit leave: after alice leaves, the room's
// audio publisher state is cleared (observed via bob's audio-off presence).
func TestAudioTeardownOnLeave(t *testing.T) {
	ts, _ := newTestServer(t)
	alice := dial(t, ts)
	send(t, alice, Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readType(t, alice, TypeHistory)
	readType(t, alice, TypeRoster)

	bob := dial(t, ts)
	send(t, bob, Envelope{Type: TypeJoin, Room: "123456", Nick: "bob"})
	readType(t, bob, TypeHistory)
	readType(t, bob, TypeRoster)
	readType(t, alice, TypePresence) // bob joined

	wc := &wsClient{c: alice}
	pc := audioNegotiate(t, wc, "alice")
	done := make(chan struct{})
	defer close(done)
	defer func() { _ = pc.Close() }()
	pumpSignaling(t, wc, pc, done)
	if !waitConnected(t, pc) {
		t.Fatalf("alice audio did not connect")
	}
	// Bob should see alice audio-on.
	if !awaitPresenceReason(t, bob, "alice", PresenceAudioOn) {
		t.Fatalf("bob did not see alice audio-on")
	}

	// Alice leaves; bob should see alice audio-off after teardown.
	_ = wc.write(Envelope{Type: TypeLeave})
	if !awaitPresenceReason(t, bob, "alice", PresenceAudioOff) {
		t.Fatalf("bob did not see alice audio-off after leave")
	}
}

// videoNegotiate joins the SFU publishing both an Opus audio track and a VP8
// video track over one peer connection, returning the client PC. The caller
// must have already sent join and read history+roster.
func videoNegotiate(t *testing.T, wc *wsClient, name string) *webrtc.PeerConnection {
	t.Helper()
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("client pc: %v", err)
	}
	pc.OnICECandidate(func(cand *webrtc.ICECandidate) {
		if cand == nil {
			return
		}
		j := cand.ToJSON()
		env := Envelope{Type: TypeWebRTCICE, Candidate: j.Candidate}
		if j.SDPMid != nil {
			env.SDPMid = *j.SDPMid
		}
		if j.SDPMLineIndex != nil {
			idx := *j.SDPMLineIndex
			env.SDPMLineIndex = &idx
		}
		_ = wc.write(env)
	})

	audio, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus}, "audio", "pub-"+name)
	if err != nil {
		t.Fatalf("client audio track: %v", err)
	}
	if _, err := pc.AddTrack(audio); err != nil {
		t.Fatalf("client AddTrack audio: %v", err)
	}
	video, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8}, "video", "pub-"+name)
	if err != nil {
		t.Fatalf("client video track: %v", err)
	}
	if _, err := pc.AddTrack(video); err != nil {
		t.Fatalf("client AddTrack video: %v", err)
	}
	go func() {
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for range tick.C {
			if err := audio.WriteSample(media.Sample{Data: []byte{0xf8, 0xff, 0xfe}, Duration: 20 * time.Millisecond}); err != nil {
				return
			}
			// A minimal VP8 payload (keyframe-ish header) is enough to drive
			// RTP forwarding for the presence assertion.
			_ = video.WriteSample(media.Sample{Data: []byte{0x10, 0x00, 0x00}, Duration: 33 * time.Millisecond})
		}
	}()

	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatalf("CreateOffer: %v", err)
	}
	if err := pc.SetLocalDescription(offer); err != nil {
		t.Fatalf("SetLocalDescription: %v", err)
	}
	_ = wc.write(Envelope{Type: TypeWebRTCOffer, SDP: offer.SDP})
	return pc
}

// A joined occupant publishing video causes the room to broadcast video-on to
// other occupants, and video-off after the publisher leaves.
func TestVideoNegotiationBroadcastsPresence(t *testing.T) {
	ts, _ := newTestServer(t)
	alice := dial(t, ts)
	send(t, alice, Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readType(t, alice, TypeHistory)
	readType(t, alice, TypeRoster)

	bob := dial(t, ts)
	send(t, bob, Envelope{Type: TypeJoin, Room: "123456", Nick: "bob"})
	readType(t, bob, TypeHistory)
	readType(t, bob, TypeRoster)
	readType(t, alice, TypePresence) // bob joined

	wc := &wsClient{c: alice}
	pc := videoNegotiate(t, wc, "alice")
	done := make(chan struct{})
	defer close(done)
	defer func() { _ = pc.Close() }()
	pumpSignaling(t, wc, pc, done)
	if !waitConnected(t, pc) {
		t.Fatalf("alice media did not connect")
	}

	// Bob should observe alice publishing video.
	if !awaitPresenceReason(t, bob, "alice", PresenceVideoOn) {
		t.Fatalf("bob did not see alice video-on")
	}

	// Alice leaves; bob should see alice video-off after teardown.
	_ = wc.write(Envelope{Type: TypeLeave})
	if !awaitPresenceReason(t, bob, "alice", PresenceVideoOff) {
		t.Fatalf("bob did not see alice video-off after leave")
	}
}

// awaitPresenceReason reads presence envelopes until one matches nick+reason.
func awaitPresenceReason(t *testing.T, c *websocket.Conn, nick, reason string) bool {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	for i := 0; i < 30; i++ {
		var env Envelope
		if err := c.ReadJSON(&env); err != nil {
			return false
		}
		if env.Type == TypePresence && env.Nick == nick && env.Reason == reason {
			return true
		}
	}
	return false
}
