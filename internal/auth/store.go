// Package auth owns user accounts (persisted, hashed passwords) and JWT
// issuance/verification. It is separate from the pure domain package so the
// domain stays framework- and storage-free.
package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite" // cgo-free SQLite driver

	"golang.org/x/crypto/bcrypt"
)

// Auth-related sentinel errors. Callers classify with errors.Is.
var (
	// ErrUserExists indicates a signup for an already-taken username.
	ErrUserExists = errors.New("user already exists")
	// ErrInvalidCredentials indicates a failed login (unknown user or bad pw).
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidInput indicates an empty username or password.
	ErrInvalidInput = errors.New("invalid input")
)

// UserStore persists user accounts. A future file/Postgres impl can replace
// the SQLite one behind this interface.
type UserStore interface {
	// Create stores a new user with a hashed password. Returns ErrUserExists
	// if the username is taken, ErrInvalidInput if inputs are empty.
	Create(username, password string) error
	// Verify checks a login; returns ErrInvalidCredentials on mismatch.
	Verify(username, password string) error
	// Close releases the store.
	Close() error
}

// SQLiteStore is a UserStore backed by a single SQLite file.
type SQLiteStore struct {
	db *sql.DB
}

// OpenSQLiteStore opens (creating parent dirs and schema as needed) the user
// database at path.
func OpenSQLiteStore(path string) (*SQLiteStore, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create user db dir: %w", err)
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open user db: %w", err)
	}
	if _, err := db.ExecContext(context.Background(), `CREATE TABLE IF NOT EXISTS users (
		username TEXT PRIMARY KEY,
		password_hash TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate user db: %w", err)
	}
	return &SQLiteStore{db: db}, nil
}

// Create implements UserStore.
func (s *SQLiteStore) Create(username, password string) error {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	_, err = s.db.ExecContext(context.Background(), `INSERT INTO users (username, password_hash) VALUES (?, ?)`, username, string(hash))
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "PRIMARY") {
			return ErrUserExists
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

// Verify implements UserStore.
func (s *SQLiteStore) Verify(username, password string) error {
	username = strings.TrimSpace(username)
	var hash string
	err := s.db.QueryRowContext(context.Background(), `SELECT password_hash FROM users WHERE username = ?`, username).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidCredentials
	}
	if err != nil {
		return fmt.Errorf("query user: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return ErrInvalidCredentials
	}
	return nil
}

// Close implements UserStore.
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
