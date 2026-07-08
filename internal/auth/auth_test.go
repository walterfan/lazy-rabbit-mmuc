package auth

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func newStore(t *testing.T) *SQLiteStore {
	t.Helper()
	path := filepath.Join(t.TempDir(), "users.db")
	s, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestSignupAndLogin(t *testing.T) {
	s := newStore(t)

	tests := []struct {
		name     string
		user     string
		pass     string
		presetup bool
		wantErr  error
	}{
		{"valid signup", "alice", "secret1", false, nil},
		{"empty username", "", "secret1", false, ErrInvalidInput},
		{"empty password", "carol", "", false, ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := s.Create(tt.user, tt.pass); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create = %v, want %v", err, tt.wantErr)
			}
		})
	}

	// Duplicate username.
	if err := s.Create("alice", "other"); !errors.Is(err, ErrUserExists) {
		t.Fatalf("duplicate Create = %v, want ErrUserExists", err)
	}

	// Login cases.
	if err := s.Verify("alice", "secret1"); err != nil {
		t.Fatalf("Verify correct = %v, want nil", err)
	}
	if err := s.Verify("alice", "wrong"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Verify wrong = %v, want ErrInvalidCredentials", err)
	}
	if err := s.Verify("ghost", "secret1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Verify unknown = %v, want ErrInvalidCredentials", err)
	}
}

func TestPasswordIsHashed(t *testing.T) {
	s := newStore(t)
	if err := s.Create("alice", "plaintext"); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRow(`SELECT password_hash FROM users WHERE username = ?`, "alice").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash == "plaintext" || hash == "" {
		t.Fatalf("password not hashed: %q", hash)
	}
}

func TestAccountPersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "users.db")
	s1, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s1.Create("alice", "secret1"); err != nil {
		t.Fatal(err)
	}
	_ = s1.Close()

	s2, err := OpenSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	if err := s2.Verify("alice", "secret1"); err != nil {
		t.Fatalf("login after reopen = %v, want nil", err)
	}
}

func TestTokenIssueVerify(t *testing.T) {
	ts := NewTokenService("test-secret", time.Hour)
	tok, err := ts.Issue("alice")
	if err != nil {
		t.Fatal(err)
	}
	sub, err := ts.Verify(tok)
	if err != nil || sub != "alice" {
		t.Fatalf("Verify = %q, %v; want alice, nil", sub, err)
	}

	// Tampered token rejected.
	if _, err := ts.Verify(tok + "x"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("tampered token = %v, want ErrInvalidToken", err)
	}

	// Wrong secret rejected.
	other := NewTokenService("different-secret", time.Hour)
	if _, err := other.Verify(tok); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("wrong-secret verify = %v, want ErrInvalidToken", err)
	}
}

func TestTokenExpiry(t *testing.T) {
	ts := NewTokenService("test-secret", -time.Minute) // already expired
	// NewTokenService clamps ttl<=0 to 24h, so force expiry differently:
	ts.ttl = time.Millisecond
	tok, err := ts.Issue("alice")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if _, err := ts.Verify(tok); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired token = %v, want ErrInvalidToken", err)
	}
}
