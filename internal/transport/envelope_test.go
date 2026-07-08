package transport

import (
	"encoding/json"
	"strings"
	"testing"
)

// New WebRTC signaling fields round-trip through JSON and are omitted when
// empty, so older clients that don't send them are unaffected.
func TestEnvelopeSignalingRoundTrip(t *testing.T) {
	idx := uint16(0)
	in := Envelope{
		Type:          TypeWebRTCICE,
		Room:          "123456",
		Nick:          "alice",
		Target:        "bob",
		SDP:           "v=0...",
		Candidate:     "candidate:1 1 udp 2122260223 192.168.1.2 54321 typ host",
		SDPMid:        "0",
		SDPMLineIndex: &idx,
	}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out Envelope
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out.SDP != in.SDP || out.Candidate != in.Candidate || out.SDPMid != in.SDPMid || out.Target != in.Target {
		t.Fatalf("round-trip mismatch: %+v", out)
	}
	if out.SDPMLineIndex == nil || *out.SDPMLineIndex != idx {
		t.Fatalf("sdpMLineIndex not preserved: %+v", out.SDPMLineIndex)
	}
}

// An envelope with no signaling fields omits them entirely (backward compat).
func TestEnvelopeOmitsEmptySignalingFields(t *testing.T) {
	b, err := json.Marshal(Envelope{Type: TypeMessage, Body: "hi"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	s := string(b)
	for _, field := range []string{"sdp", "candidate", "sdpMid", "sdpMLineIndex", "target", "publishing"} {
		if strings.Contains(s, field) {
			t.Fatalf("expected %q to be omitted, got %s", field, s)
		}
	}
}

// Publishing flag on the occupant view round-trips and is omitted when false.
func TestOccupantViewPublishing(t *testing.T) {
	b, _ := json.Marshal(OccupantView{Name: "alice", Role: "owner", Presence: "online", Publishing: true})
	if !strings.Contains(string(b), "\"publishing\":true") {
		t.Fatalf("publishing not serialized: %s", b)
	}
	b2, _ := json.Marshal(OccupantView{Name: "bob", Role: "participant", Presence: "online"})
	if strings.Contains(string(b2), "publishing") {
		t.Fatalf("publishing should be omitted when false: %s", b2)
	}
}
