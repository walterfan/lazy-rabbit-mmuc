// Package domain holds the pure chat business rules (rooms, occupants,
// messages). It imports no web framework so it can be unit-tested directly.
package domain

import (
	"errors"
	"time"
)

// Role is an occupant's role within a room.
type Role string

const (
	// RoleOwner is the first occupant (host) of a room.
	RoleOwner Role = "owner"
	// RoleParticipant is any occupant that is not the host.
	RoleParticipant Role = "participant"
)

// Limits are the configured validation bounds for rooms and messages.
type Limits struct {
	MaxRoomNumberLen int
	MaxNameLen       int
	MaxBodyLen       int
}

// DefaultLimits returns the default validation bounds.
func DefaultLimits() Limits {
	return Limits{
		MaxRoomNumberLen: 64,
		MaxNameLen:       64,
		MaxBodyLen:       4096,
	}
}

// Sentinel errors returned by the domain. Callers use errors.Is to classify.
var (
	// ErrValidation indicates a malformed input (empty/oversized field).
	ErrValidation = errors.New("validation error")
	// ErrNameTaken indicates the name is already used in the target room.
	ErrNameTaken = errors.New("name already in use")
	// ErrUnauthorized indicates a wrong or missing room password.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrNotOccupant indicates the sender is not a current occupant.
	ErrNotOccupant = errors.New("not an occupant")
	// ErrNoRoom indicates the room does not exist.
	ErrNoRoom = errors.New("room not found")
	// ErrForbidden indicates the caller lacks permission (e.g. non-owner kick).
	ErrForbidden = errors.New("forbidden")
)

// PasswordRule selects the allowed charset for a room password.
type PasswordRule string

const (
	// PasswordRuleDigits allows only digits.
	PasswordRuleDigits PasswordRule = "digits"
	// PasswordRuleAlphanumeric allows letters and digits.
	PasswordRuleAlphanumeric PasswordRule = "alphanumeric"
)

// Settings is the immutable server policy loaded once at startup.
type Settings struct {
	// AllowGuests permits joining without an authenticated token when true.
	AllowGuests bool
	// EnforceRoomPassword requires every room to have a password when true.
	EnforceRoomPassword bool
	// PasswordRule selects the room-password charset (digits or alphanumeric).
	PasswordRule PasswordRule
}

// DefaultSettings returns the documented defaults: guests allowed, passwords
// optional, alphanumeric room passwords.
func DefaultSettings() Settings {
	return Settings{
		AllowGuests:         true,
		EnforceRoomPassword: false,
		PasswordRule:        PasswordRuleAlphanumeric,
	}
}

// Presence is an occupant's connection state within a room.
type Presence string

const (
	// PresenceOnline means the occupant has a live connection.
	PresenceOnline Presence = "online"
	// PresenceOffline means the occupant's connection was lost but the
	// occupant is retained in the roster (e.g. awaiting reconnect).
	PresenceOffline Presence = "offline"
)

// Occupant is a member of a room.
type Occupant struct {
	Name     string
	Role     Role
	Presence Presence
}

// Message is a text message broadcast within a room.
type Message struct {
	Seq    int64
	Room   string
	Sender string
	Body   string
	TS     time.Time
}
