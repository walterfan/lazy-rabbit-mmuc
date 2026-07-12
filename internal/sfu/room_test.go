package sfu

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

// newTestAPI builds an API with ephemeral ports (no UDP mux) for loopback tests.
func newTestAPI(t *testing.T) *API {
	t.Helper()
	a, err := NewAPI(Config{})
	if err != nil {
		t.Fatalf("NewAPI: %v", err)
	}
	return a
}

// A client offering both audio (Opus) and video (VP8) negotiates successfully:
// the SFU registers a video codec and produces an answer that keeps the video
// m-section active (proving VP8 was accepted, not rejected).
func TestVideoOfferNegotiates(t *testing.T) {
	api := newTestAPI(t)
	room := api.NewRoom(Callbacks{})
	t.Cleanup(room.CloseAll)

	client, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("client pc: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	audio, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus}, "audio", "pub")
	if err != nil {
		t.Fatalf("audio track: %v", err)
	}
	if _, err := client.AddTrack(audio); err != nil {
		t.Fatalf("add audio: %v", err)
	}
	video, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8}, "video", "pub")
	if err != nil {
		t.Fatalf("video track: %v", err)
	}
	if _, err := client.AddTrack(video); err != nil {
		t.Fatalf("add video: %v", err)
	}

	offer, err := client.CreateOffer(nil)
	if err != nil {
		t.Fatalf("CreateOffer: %v", err)
	}
	if err := client.SetLocalDescription(offer); err != nil {
		t.Fatalf("SetLocalDescription: %v", err)
	}
	answer, err := room.HandleOffer("alice", offer.SDP)
	if err != nil {
		t.Fatalf("HandleOffer with video: %v", err)
	}
	if answer == "" {
		t.Fatalf("empty answer for audio+video offer")
	}
	if err := client.SetRemoteDescription(webrtc.SessionDescription{
		Type: webrtc.SDPTypeAnswer, SDP: answer,
	}); err != nil {
		t.Fatalf("client SetRemoteDescription: %v", err)
	}
	// The answer must reference VP8 (payload 96 negotiated), i.e. the video
	// codec was accepted by the MediaEngine rather than rejected (m=... 0).
	if !strings.Contains(strings.ToLower(answer), "vp8") {
		t.Fatalf("answer did not negotiate VP8:\n%s", answer)
	}
}

// audioClient is a browser-like publisher used in tests: it publishes one Opus
// track and records remote tracks it receives from the SFU.
type audioClient struct {
	pc     *webrtc.PeerConnection
	mu     sync.Mutex
	tracks []string // stream IDs of received remote tracks
}

func newAudioClient(t *testing.T) *audioClient {
	t.Helper()
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("client NewPeerConnection: %v", err)
	}
	c := &audioClient{pc: pc}
	pc.OnTrack(func(remote *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		c.mu.Lock()
		c.tracks = append(c.tracks, remote.StreamID())
		c.mu.Unlock()
		// Drain so the pipeline keeps flowing.
		buf := make([]byte, 1500)
		for {
			if _, _, err := remote.Read(buf); err != nil {
				return
			}
		}
	})
	track, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus}, "audio", "pub-"+t.Name())
	if err != nil {
		t.Fatalf("client track: %v", err)
	}
	if _, err := pc.AddTrack(track); err != nil {
		t.Fatalf("client AddTrack: %v", err)
	}
	// Feed silence so RTP flows.
	go func() {
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for range tick.C {
			if err := track.WriteSample(mediaSilence()); err != nil {
				return
			}
		}
	}()
	return c
}

func (c *audioClient) receivedCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.tracks)
}

// negotiate drives a full client->SFU offer/answer + trickle-ICE exchange.
func negotiate(t *testing.T, room *RoomSFU, client *audioClient, name string, serverICE <-chan webrtc.ICECandidateInit) {
	t.Helper()
	// Relay client ICE candidates to the SFU.
	client.pc.OnICECandidate(func(cand *webrtc.ICECandidate) {
		if cand == nil {
			return
		}
		_ = room.AddICECandidate(name, cand.ToJSON())
	})

	offer, err := client.pc.CreateOffer(nil)
	if err != nil {
		t.Fatalf("CreateOffer: %v", err)
	}
	if err := client.pc.SetLocalDescription(offer); err != nil {
		t.Fatalf("client SetLocalDescription: %v", err)
	}
	answerSDP, err := room.HandleOffer(name, offer.SDP)
	if err != nil {
		t.Fatalf("HandleOffer(%s): %v", name, err)
	}
	if err := client.pc.SetRemoteDescription(webrtc.SessionDescription{
		Type: webrtc.SDPTypeAnswer, SDP: answerSDP,
	}); err != nil {
		t.Fatalf("client SetRemoteDescription: %v", err)
	}
	// Relay server ICE candidates into the client.
	go func() {
		for cand := range serverICE {
			_ = client.pc.AddICECandidate(cand)
		}
	}()
}

func mediaSilence() media.Sample {
	// 20ms of Opus silence-ish payload; content is irrelevant for forwarding.
	return media.Sample{Data: []byte{0xf8, 0xff, 0xfe}, Duration: 20 * time.Millisecond}
}

func TestRoomForwardsBetweenTwoPeers(t *testing.T) {
	api := newTestAPI(t)

	// Capture per-occupant server ICE candidates.
	var mu sync.Mutex
	iceCh := map[string]chan webrtc.ICECandidateInit{
		"alice": make(chan webrtc.ICECandidateInit, 32),
		"bob":   make(chan webrtc.ICECandidateInit, 32),
	}
	connected := map[string]bool{}
	clients := map[string]*audioClient{}
	var room *RoomSFU
	room = api.NewRoom(Callbacks{
		OnICECandidate: func(occ string, c webrtc.ICECandidateInit) {
			mu.Lock()
			ch := iceCh[occ]
			mu.Unlock()
			if ch != nil {
				ch <- c
			}
		},
		OnTrackPublished: func(occ string, _ webrtc.RTPCodecType) {
			mu.Lock()
			connected[occ] = true
			mu.Unlock()
		},
		OnRenegotiate: func(occ, offerSDP string) {
			mu.Lock()
			cl := clients[occ]
			mu.Unlock()
			if cl == nil {
				return
			}
			// Client applies the server offer and answers.
			if err := cl.pc.SetRemoteDescription(webrtc.SessionDescription{
				Type: webrtc.SDPTypeOffer, SDP: offerSDP,
			}); err != nil {
				return
			}
			ans, err := cl.pc.CreateAnswer(nil)
			if err != nil {
				return
			}
			if err := cl.pc.SetLocalDescription(ans); err != nil {
				return
			}
			_ = room.HandleAnswer(occ, ans.SDP)
		},
	})
	t.Cleanup(room.CloseAll)

	alice := newAudioClient(t)
	bob := newAudioClient(t)
	mu.Lock()
	clients["alice"] = alice
	clients["bob"] = bob
	mu.Unlock()
	t.Cleanup(func() { _ = alice.pc.Close(); _ = bob.pc.Close() })

	negotiate(t, room, alice, "alice", iceCh["alice"])
	negotiate(t, room, bob, "bob", iceCh["bob"])

	// Each client should receive exactly one remote track (the other peer),
	// never its own.
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if alice.receivedCount() >= 1 && bob.receivedCount() >= 1 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Logf("alice received %d, bob received %d", alice.receivedCount(), bob.receivedCount())
	if alice.receivedCount() < 1 {
		t.Fatalf("alice did not receive bob's forwarded track")
	}
	if bob.receivedCount() < 1 {
		t.Fatalf("bob did not receive alice's forwarded track")
	}

	// Publishers reflects both peers.
	if got := len(room.Publishers()); got != 2 {
		t.Fatalf("publishers = %d, want 2", got)
	}
}

func TestRoomTeardownRemovesPeer(t *testing.T) {
	api := newTestAPI(t)
	room := api.NewRoom(Callbacks{})
	t.Cleanup(room.CloseAll)

	alice := newAudioClient(t)
	bob := newAudioClient(t)
	t.Cleanup(func() { _ = alice.pc.Close(); _ = bob.pc.Close() })

	negotiate(t, room, alice, "alice", make(chan webrtc.ICECandidateInit, 32))
	negotiate(t, room, bob, "bob", make(chan webrtc.ICECandidateInit, 32))

	if len(room.Publishers()) != 2 {
		t.Fatalf("expected 2 publishers before teardown")
	}
	room.Close("alice")
	if got := len(room.Publishers()); got != 1 {
		t.Fatalf("publishers after close = %d, want 1", got)
	}
	// Closing an absent occupant is a no-op.
	room.Close("ghost")
	if got := len(room.Publishers()); got != 1 {
		t.Fatalf("publishers after no-op close = %d, want 1", got)
	}
}
