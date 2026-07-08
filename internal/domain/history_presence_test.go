package domain

import (
	"errors"
	"testing"
)

func TestHistoryAppendAndOrdering(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	if _, err := r.Join("alice", ""); err != nil {
		t.Fatal(err)
	}
	if got := r.History(); len(got) != 0 {
		t.Fatalf("empty room history = %d, want 0", len(got))
	}
	for _, body := range []string{"a", "b", "c"} {
		if _, err := r.NewMessage("alice", body); err != nil {
			t.Fatalf("NewMessage(%q): %v", body, err)
		}
	}
	hist := r.History()
	if len(hist) != 3 {
		t.Fatalf("history len = %d, want 3", len(hist))
	}
	for i := 1; i < len(hist); i++ {
		if hist[i-1].Seq >= hist[i].Seq {
			t.Fatalf("history not ascending by seq: %d then %d", hist[i-1].Seq, hist[i].Seq)
		}
	}
	if hist[0].Body != "a" || hist[2].Body != "c" {
		t.Fatalf("history order wrong: %q .. %q", hist[0].Body, hist[2].Body)
	}
}

func TestHistoryBoundedEviction(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	r.historyCap = 3
	if _, err := r.Join("alice", ""); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"m1", "m2", "m3", "m4", "m5"} {
		if _, err := r.NewMessage("alice", body); err != nil {
			t.Fatalf("NewMessage(%q): %v", body, err)
		}
	}
	hist := r.History()
	if len(hist) != 3 {
		t.Fatalf("history len = %d, want 3 (bounded)", len(hist))
	}
	// Oldest evicted: expect m3, m4, m5.
	if hist[0].Body != "m3" || hist[1].Body != "m4" || hist[2].Body != "m5" {
		t.Fatalf("eviction wrong, got %q %q %q", hist[0].Body, hist[1].Body, hist[2].Body)
	}
	// Sequence numbers must remain ascending after eviction.
	if hist[0].Seq >= hist[1].Seq || hist[1].Seq >= hist[2].Seq {
		t.Fatalf("seq not ascending after eviction: %v", hist)
	}
}

func TestHistorySnapshotIsCopy(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	if _, err := r.Join("alice", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := r.NewMessage("alice", "orig"); err != nil {
		t.Fatal(err)
	}
	snap := r.History()
	snap[0].Body = "mutated"
	if r.History()[0].Body != "orig" {
		t.Fatal("History() must return a copy, not the internal slice")
	}
}

func TestJoinDefaultsOnline(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	occ, err := r.Join("alice", "")
	if err != nil {
		t.Fatal(err)
	}
	if occ.Presence != PresenceOnline {
		t.Fatalf("joined presence = %q, want online", occ.Presence)
	}
}

func TestMarkOfflineKeepsInRoster(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	if _, err := r.Join("alice", ""); err != nil {
		t.Fatal(err)
	}
	if !r.MarkOffline("alice") {
		t.Fatal("MarkOffline should report a transition")
	}
	if !r.HasOccupant("alice") {
		t.Fatal("offline occupant must remain in roster")
	}
	occs := r.Occupants()
	if len(occs) != 1 || occs[0].Presence != PresenceOffline {
		t.Fatalf("occupant not offline: %+v", occs)
	}
	// Idempotent: marking an already-offline occupant reports no transition.
	if r.MarkOffline("alice") {
		t.Fatal("second MarkOffline should report no transition")
	}
	// Absent occupant reports no transition.
	if r.MarkOffline("ghost") {
		t.Fatal("MarkOffline on absent occupant should report no transition")
	}
}

func TestReconnectFlipsOnline(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	orig, err := r.Join("alice", "")
	if err != nil {
		t.Fatal(err)
	}
	if orig.Role != RoleOwner {
		t.Fatalf("alice role = %v, want owner", orig.Role)
	}
	r.MarkOffline("alice")

	rejoined, err := r.Join("alice", "")
	if err != nil {
		t.Fatalf("reconnect should succeed, got %v", err)
	}
	if rejoined.Presence != PresenceOnline {
		t.Fatalf("reconnect presence = %q, want online", rejoined.Presence)
	}
	if rejoined.Role != RoleOwner {
		t.Fatalf("reconnect must preserve role, got %v", rejoined.Role)
	}
}

func TestJoinCollisionWithOnlineFails(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	if _, err := r.Join("alice", ""); err != nil {
		t.Fatal(err)
	}
	// alice is online; a second join with the same name must fail.
	if _, err := r.Join("alice", ""); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("online name collision err = %v, want ErrNameTaken", err)
	}
}

func TestExplicitLeaveRemoves(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	if _, err := r.Join("alice", ""); err != nil {
		t.Fatal(err)
	}
	r.Leave("alice")
	if r.HasOccupant("alice") {
		t.Fatal("explicit leave must remove occupant from roster")
	}
}
