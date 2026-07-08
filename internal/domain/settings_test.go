package domain

import (
	"errors"
	"testing"
)

func TestValidateRoomNumberRule(t *testing.T) {
	s := DefaultSettings()
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid 6 digits", "123456", nil},
		{"valid 9 digits", "123456789", nil},
		{"too short", "123", ErrValidation},
		{"too long", "1234567890", ErrValidation},
		{"non-digit", "12ab56", ErrValidation},
		{"empty", "", ErrValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := s.ValidateRoomNumberRule(tt.input); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateRoomNumberRule(%q) = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidatePasswordRule(t *testing.T) {
	tests := []struct {
		name    string
		rule    PasswordRule
		input   string
		wantErr error
	}{
		{"empty allowed", PasswordRuleDigits, "", nil},
		{"digits ok under digits", PasswordRuleDigits, "123456", nil},
		{"letters rejected under digits", PasswordRuleDigits, "abc123", ErrValidation},
		{"alnum ok under alphanumeric", PasswordRuleAlphanumeric, "abc123", nil},
		{"digits ok under alphanumeric", PasswordRuleAlphanumeric, "123456", nil},
		{"symbol rejected", PasswordRuleAlphanumeric, "abc!23", ErrValidation},
		{"too short", PasswordRuleAlphanumeric, "12345", ErrValidation},
		{"too long", PasswordRuleAlphanumeric, "1234567890", ErrValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Settings{PasswordRule: tt.rule}
			if err := s.ValidatePasswordRule(tt.input); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidatePasswordRule(%q) = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestRequirePassword(t *testing.T) {
	tests := []struct {
		name     string
		enforce  bool
		password string
		wantErr  error
	}{
		{"not enforced empty ok", false, "", nil},
		{"enforced with password ok", true, "123456", nil},
		{"enforced empty rejected", true, "", ErrValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Settings{EnforceRoomPassword: tt.enforce}
			if err := s.RequirePassword(tt.password); !errors.Is(err, tt.wantErr) {
				t.Fatalf("RequirePassword = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
