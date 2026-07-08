package domain

import (
	"fmt"
	"time"
)

// DefaultHistoryCap is the default maximum number of messages retained per
// room for replay to newcomers.
const DefaultHistoryCap = 100

// Room is a MUC-style chat room keyed by room number. It is not safe for
// concurrent use on its own; the hub (transport layer) owns a Room and
// serializes access via a single goroutine.
type Room struct {
	Number     string
	password   string // empty means open (no password)
	hasPass    bool
	occupants  map[string]Occupant // keyed by name
	seq        int64
	now        func() time.Time
	history    []Message // bounded, oldest-first buffer of recent messages
	historyCap int
}

// NewRoom creates an empty room with the given number and optional password.
// An empty password string means the room is open.
func NewRoom(number, password string, now func() time.Time) *Room {
	if now == nil {
		now = time.Now
	}
	return &Room{
		Number:     number,
		password:   password,
		hasPass:    password != "",
		occupants:  make(map[string]Occupant),
		now:        now,
		historyCap: DefaultHistoryCap,
	}
}

// HasPassword reports whether the room is password-protected.
func (r *Room) HasPassword() bool { return r.hasPass }

// Empty reports whether the room has no occupants.
func (r *Room) Empty() bool { return len(r.occupants) == 0 }

// Occupants returns a snapshot of the current occupants.
func (r *Room) Occupants() []Occupant {
	out := make([]Occupant, 0, len(r.occupants))
	for _, o := range r.occupants {
		out = append(out, o)
	}
	return out
}

// IsOwner reports whether the named occupant is the room owner (host).
func (r *Room) IsOwner(name string) bool {
	o, ok := r.occupants[name]
	return ok && o.Role == RoleOwner
}

// HasOccupant reports whether the named occupant is currently in the room.
func (r *Room) HasOccupant(name string) bool {
	_, ok := r.occupants[name]
	return ok
}

// Join adds an occupant with the given name after checking the password and
// name uniqueness. The first occupant becomes the owner; others are
// participants. New occupants start online. A join whose name matches an
// existing offline occupant is treated as a reconnect: the occupant is flipped
// back to online (keeping its original role) rather than rejected. A join
// matching an online occupant fails with ErrNameTaken. Returns the resulting
// occupant or a classified error.
func (r *Room) Join(name, password string) (Occupant, error) {
	if r.hasPass && password != r.password {
		return Occupant{}, fmt.Errorf("join room %s: %w", r.Number, ErrUnauthorized)
	}
	if existing, exists := r.occupants[name]; exists {
		if existing.Presence == PresenceOffline {
			existing.Presence = PresenceOnline
			r.occupants[name] = existing
			return existing, nil
		}
		return Occupant{}, fmt.Errorf("join room %s as %q: %w", r.Number, name, ErrNameTaken)
	}
	role := RoleParticipant
	if len(r.occupants) == 0 {
		role = RoleOwner
	}
	occ := Occupant{Name: name, Role: role, Presence: PresenceOnline}
	r.occupants[name] = occ
	return occ, nil
}

// Leave removes an occupant by name. It is a no-op if the name is absent.
func (r *Room) Leave(name string) {
	delete(r.occupants, name)
}

// MarkOffline sets the named occupant's presence to offline, keeping the
// occupant in the roster. It reports whether the occupant existed and
// transitioned from online to offline (false if absent or already offline).
func (r *Room) MarkOffline(name string) bool {
	occ, ok := r.occupants[name]
	if !ok || occ.Presence == PresenceOffline {
		return false
	}
	occ.Presence = PresenceOffline
	r.occupants[name] = occ
	return true
}

// NewMessage stamps a message from sender with the next sequence number and a
// server timestamp, appends it to the bounded history buffer (evicting the
// oldest when at capacity), and returns it. It returns ErrNotOccupant if the
// sender is not present.
func (r *Room) NewMessage(sender, body string) (Message, error) {
	if _, ok := r.occupants[sender]; !ok {
		return Message{}, fmt.Errorf("message in room %s: %w", r.Number, ErrNotOccupant)
	}
	r.seq++
	msg := Message{
		Seq:    r.seq,
		Room:   r.Number,
		Sender: sender,
		Body:   body,
		TS:     r.now(),
	}
	r.appendHistory(msg)
	return msg, nil
}

// appendHistory adds a message to the bounded history buffer, evicting the
// oldest message when the buffer is at capacity.
func (r *Room) appendHistory(msg Message) {
	if r.historyCap <= 0 {
		return
	}
	if len(r.history) >= r.historyCap {
		// Drop the oldest to keep the buffer bounded.
		copy(r.history, r.history[1:])
		r.history[len(r.history)-1] = msg
		return
	}
	r.history = append(r.history, msg)
}

// History returns a snapshot copy of the retained messages in ascending
// sequence order (oldest first).
func (r *Room) History() []Message {
	out := make([]Message, len(r.history))
	copy(out, r.history)
	return out
}
