package domain

import (
	"errors"
	"testing"
	"time"
)

func fixedNow() func() time.Time {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return func() time.Time { return t }
}

func TestValidateRoomNumber(t *testing.T) {
	l := DefaultLimits()
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid numeric", "1234", nil},
		{"empty", "", ErrValidation},
		{"blank whitespace", "   ", ErrValidation},
		{"too long", string(make([]byte, l.MaxRoomNumberLen+1)), ErrValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := l.ValidateRoomNumber(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateRoomNumber(%q) err = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidateName(t *testing.T) {
	l := DefaultLimits()
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid", "alice", nil},
		{"empty", "", ErrValidation},
		{"blank", "  ", ErrValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := l.ValidateName(tt.input); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateName(%q) err = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidateBody(t *testing.T) {
	l := DefaultLimits()
	long := make([]rune, l.MaxBodyLen+1)
	for i := range long {
		long[i] = 'x'
	}
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid", "hello", nil},
		{"empty", "", ErrValidation},
		{"oversized", string(long), ErrValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := l.ValidateBody(tt.input); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateBody err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRoomJoinRolesAndUniqueness(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())

	alice, err := r.Join("alice", "")
	if err != nil {
		t.Fatalf("alice join: %v", err)
	}
	if alice.Role != RoleOwner {
		t.Fatalf("first occupant role = %v, want owner", alice.Role)
	}

	bob, err := r.Join("bob", "")
	if err != nil {
		t.Fatalf("bob join: %v", err)
	}
	if bob.Role != RoleParticipant {
		t.Fatalf("second occupant role = %v, want participant", bob.Role)
	}

	if _, err := r.Join("alice", ""); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("duplicate name err = %v, want ErrNameTaken", err)
	}
}

func TestSameNameDifferentRooms(t *testing.T) {
	reg := NewMemRegistry(fixedNow())
	r1, _ := reg.GetOrCreate("1234", "")
	r2, _ := reg.GetOrCreate("5678", "")
	if _, err := r1.Join("alice", ""); err != nil {
		t.Fatalf("alice in 1234: %v", err)
	}
	if _, err := r2.Join("alice", ""); err != nil {
		t.Fatalf("alice in 5678 should be allowed: %v", err)
	}
}

func TestRoomPassword(t *testing.T) {
	tests := []struct {
		name     string
		roomPass string
		supplied string
		wantErr  error
	}{
		{"open room no password", "", "", nil},
		{"open room ignores supplied", "", "whatever", nil},
		{"protected correct", "secret", "secret", nil},
		{"protected wrong", "secret", "wrong", ErrUnauthorized},
		{"protected missing", "secret", "", ErrUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRoom("1234", tt.roomPass, fixedNow())
			_, err := r.Join("bob", tt.supplied)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Join err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestSequenceOrderingAndMetadata(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	if _, err := r.Join("alice", ""); err != nil {
		t.Fatal(err)
	}
	m1, err := r.NewMessage("alice", "m1")
	if err != nil {
		t.Fatal(err)
	}
	m2, err := r.NewMessage("alice", "m2")
	if err != nil {
		t.Fatal(err)
	}
	if m1.Seq >= m2.Seq {
		t.Fatalf("seq not increasing: %d then %d", m1.Seq, m2.Seq)
	}
	if m1.Sender != "alice" || m1.Room != "1234" || m1.TS.IsZero() {
		t.Fatalf("message metadata incomplete: %+v", m1)
	}
}

func TestMessageFromNonOccupant(t *testing.T) {
	r := NewRoom("1234", "", fixedNow())
	if _, err := r.NewMessage("ghost", "hi"); !errors.Is(err, ErrNotOccupant) {
		t.Fatalf("non-occupant message err = %v, want ErrNotOccupant", err)
	}
}

func TestRegistryAutoCreateAndCleanup(t *testing.T) {
	reg := NewMemRegistry(fixedNow())
	r, created := reg.GetOrCreate("1234", "")
	if !created {
		t.Fatal("first GetOrCreate should create")
	}
	if _, again := reg.GetOrCreate("1234", ""); again {
		t.Fatal("second GetOrCreate should not create")
	}
	if _, err := r.Join("alice", ""); err != nil {
		t.Fatal(err)
	}
	if reg.OccupantCount() != 1 {
		t.Fatalf("occupant count = %d, want 1", reg.OccupantCount())
	}
	r.Leave("alice")
	if r.Empty() {
		reg.Remove("1234")
	}
	if reg.Count() != 0 {
		t.Fatalf("room count after cleanup = %d, want 0", reg.Count())
	}
}
