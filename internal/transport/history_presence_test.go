package transport

import (
	"testing"
	"time"
)

// Late joiner receives retained history in order, then the roster; and does
// not receive its own "joined" presence event.
func TestLateJoinerReceivesHistory(t *testing.T) {
	ts, _ := newTestServer(t)

	alice := dial(t, ts)
	send(t, alice, Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readType(t, alice, TypeHistory) // empty history for the first joiner
	readType(t, alice, TypeRoster)

	// Alice sends two messages before anyone else joins.
	send(t, alice, Envelope{Type: TypeMessage, Body: "first"})
	readType(t, alice, TypeMessage)
	send(t, alice, Envelope{Type: TypeMessage, Body: "second"})
	readType(t, alice, TypeMessage)

	// Bob joins late and must receive the retained history in order.
	bob := dial(t, ts)
	send(t, bob, Envelope{Type: TypeJoin, Room: "123456", Nick: "bob"})
	hist := readType(t, bob, TypeHistory)
	if len(hist.Messages) != 2 {
		t.Fatalf("history len = %d, want 2 (%+v)", len(hist.Messages), hist.Messages)
	}
	if hist.Messages[0].Body != "first" || hist.Messages[1].Body != "second" {
		t.Fatalf("history order wrong: %+v", hist.Messages)
	}
	if hist.Messages[0].Seq >= hist.Messages[1].Seq {
		t.Fatalf("history seq not ascending: %+v", hist.Messages)
	}
	roster := readType(t, bob, TypeRoster)
	if len(roster.Occupants) != 2 {
		t.Fatalf("bob roster = %+v", roster.Occupants)
	}
}

// The joining occupant does not receive its own "joined" presence event,
// while existing occupants do (with role + online presence).
func TestJoinerDoesNotReceiveOwnJoinEvent(t *testing.T) {
	ts, _ := newTestServer(t)

	alice := dial(t, ts)
	send(t, alice, Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readType(t, alice, TypeHistory)
	readType(t, alice, TypeRoster)

	bob := dial(t, ts)
	send(t, bob, Envelope{Type: TypeJoin, Room: "123456", Nick: "bob"})
	readType(t, bob, TypeHistory)
	readType(t, bob, TypeRoster)

	// Alice sees bob's enriched join presence.
	pres := readType(t, alice, TypePresence)
	if pres.Nick != "bob" || pres.Reason != ReasonJoined {
		t.Fatalf("alice presence = %+v", pres)
	}
	if pres.Presence != PresenceStateOnline || pres.Role == "" {
		t.Fatalf("join presence missing role/presence: %+v", pres)
	}

	// Bob must NOT receive a "joined" event about himself. Send a message from
	// alice; the next thing bob reads should be that message, not a presence.
	send(t, alice, Envelope{Type: TypeMessage, Body: "hi bob"})
	next := read(t, bob)
	if next.Type == TypePresence && next.Nick == "bob" {
		t.Fatalf("bob received its own join event: %+v", next)
	}
	if next.Type != TypeMessage || next.Body != "hi bob" {
		t.Fatalf("unexpected envelope for bob: %+v", next)
	}
}

// A dropped connection (no explicit leave) marks the occupant offline and keeps
// them in the roster; remaining occupants get a "disconnected" presence event.
func TestDisconnectMarksOffline(t *testing.T) {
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

	// Bob drops the connection without sending leave.
	_ = bob.Close()

	pres := readType(t, alice, TypePresence)
	if pres.Nick != "bob" || pres.Reason != ReasonDisconnected {
		t.Fatalf("expected disconnected presence, got %+v", pres)
	}
	if pres.Presence != PresenceStateOffline {
		t.Fatalf("disconnect presence state = %q, want offline", pres.Presence)
	}
}

// Reconnect after a disconnect flips the occupant back online rather than
// failing with name_taken.
func TestReconnectAfterDisconnect(t *testing.T) {
	ts, _ := newTestServer(t)

	// Alice (host) stays connected so the room is not torn down.
	alice := dial(t, ts)
	send(t, alice, Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readType(t, alice, TypeHistory)
	readType(t, alice, TypeRoster)

	bob := dial(t, ts)
	send(t, bob, Envelope{Type: TypeJoin, Room: "123456", Nick: "bob"})
	readType(t, bob, TypeHistory)
	readType(t, bob, TypeRoster)
	readType(t, alice, TypePresence) // bob joined

	_ = bob.Close()
	readType(t, alice, TypePresence) // bob disconnected

	// Give the hub a moment to process the disconnect.
	time.Sleep(50 * time.Millisecond)

	// Bob reconnects with the same name; must succeed.
	bob2 := dial(t, ts)
	send(t, bob2, Envelope{Type: TypeJoin, Room: "123456", Nick: "bob"})
	roster := readType(t, bob2, TypeRoster)
	if len(roster.Occupants) != 2 {
		t.Fatalf("reconnect roster = %+v", roster.Occupants)
	}
	// Alice should see bob back online.
	pres := readType(t, alice, TypePresence)
	if pres.Nick != "bob" || pres.Presence != PresenceStateOnline {
		t.Fatalf("expected bob online again, got %+v", pres)
	}
}

// Kick emits a presence event with reason "kicked".
func TestKickReasonKicked(t *testing.T) {
	ts, _ := newTestServer(t)

	host := dial(t, ts)
	send(t, host, Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readType(t, host, TypeHistory)
	readType(t, host, TypeRoster)

	bob := dial(t, ts)
	send(t, bob, Envelope{Type: TypeJoin, Room: "123456", Nick: "bob"})
	readType(t, bob, TypeHistory)
	readType(t, bob, TypeRoster)
	readType(t, host, TypePresence) // bob joined

	send(t, host, Envelope{Type: TypeKick, Nick: "bob"})
	pres := readType(t, host, TypePresence)
	if pres.Nick != "bob" || pres.Reason != ReasonKicked {
		t.Fatalf("expected kicked presence, got %+v", pres)
	}
}

// Roster occupant views carry the presence state.
func TestRosterCarriesPresence(t *testing.T) {
	ts, _ := newTestServer(t)
	alice := dial(t, ts)
	send(t, alice, Envelope{Type: TypeJoin, Room: "123456", Nick: "alice"})
	readType(t, alice, TypeHistory)
	roster := readType(t, alice, TypeRoster)
	if len(roster.Occupants) != 1 || roster.Occupants[0].Presence != PresenceStateOnline {
		t.Fatalf("roster presence missing/incorrect: %+v", roster.Occupants)
	}
}
