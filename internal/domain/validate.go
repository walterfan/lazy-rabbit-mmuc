package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidateRoomNumber checks a room number is non-empty and within length.
func (l Limits) ValidateRoomNumber(roomNumber string) error {
	if strings.TrimSpace(roomNumber) == "" {
		return fmt.Errorf("room number empty: %w", ErrValidation)
	}
	if utf8.RuneCountInString(roomNumber) > l.MaxRoomNumberLen {
		return fmt.Errorf("room number too long: %w", ErrValidation)
	}
	return nil
}

// ValidateName checks a name is non-empty and within length.
func (l Limits) ValidateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("name empty: %w", ErrValidation)
	}
	if utf8.RuneCountInString(name) > l.MaxNameLen {
		return fmt.Errorf("name too long: %w", ErrValidation)
	}
	return nil
}

// ValidateBody checks a message body is non-empty and within length.
func (l Limits) ValidateBody(body string) error {
	if body == "" {
		return fmt.Errorf("body empty: %w", ErrValidation)
	}
	if utf8.RuneCountInString(body) > l.MaxBodyLen {
		return fmt.Errorf("body too long: %w", ErrValidation)
	}
	return nil
}

const (
	minRoomNumberLen = 6
	maxRoomNumberLen = 9
	minPasswordLen   = 6
	maxPasswordLen   = 9
)

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func isAlphanumeric(s string) bool {
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		default:
			return false
		}
	}
	return true
}

// ValidateRoomNumberRule enforces the 6–9 digit room-number rule.
func (s Settings) ValidateRoomNumberRule(roomNumber string) error {
	n := len(roomNumber)
	if n < minRoomNumberLen || n > maxRoomNumberLen {
		return fmt.Errorf("room number must be %d-%d digits: %w", minRoomNumberLen, maxRoomNumberLen, ErrValidation)
	}
	if !isDigits(roomNumber) {
		return fmt.Errorf("room number must be digits only: %w", ErrValidation)
	}
	return nil
}

// ValidatePasswordRule enforces the 6–9 length and the configured charset for a
// non-empty password. An empty password is allowed here (enforcement of a
// required password is a separate check); callers gate empty passwords via
// RequirePassword when EnforceRoomPassword is set.
func (s Settings) ValidatePasswordRule(password string) error {
	if password == "" {
		return nil
	}
	n := len(password)
	if n < minPasswordLen || n > maxPasswordLen {
		return fmt.Errorf("password must be %d-%d characters: %w", minPasswordLen, maxPasswordLen, ErrValidation)
	}
	switch s.PasswordRule {
	case PasswordRuleDigits:
		if !isDigits(password) {
			return fmt.Errorf("password must be digits only: %w", ErrValidation)
		}
	case PasswordRuleAlphanumeric, "":
		if !isAlphanumeric(password) {
			return fmt.Errorf("password must be alphanumeric: %w", ErrValidation)
		}
	default:
		return fmt.Errorf("unknown password rule %q: %w", s.PasswordRule, ErrValidation)
	}
	return nil
}

// RequirePassword returns an error when a password is required by policy but
// none was supplied (used at room-create time).
func (s Settings) RequirePassword(password string) error {
	if s.EnforceRoomPassword && password == "" {
		return fmt.Errorf("room password required: %w", ErrValidation)
	}
	return nil
}
