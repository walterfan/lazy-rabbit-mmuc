package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrInvalidToken indicates a token with a bad signature or past expiry.
var ErrInvalidToken = errors.New("invalid token")

// TokenService signs and verifies HS256 JWTs carrying the username in `sub`.
type TokenService struct {
	secret []byte
	ttl    time.Duration
}

// NewTokenService returns a token service. If secret is empty, a random
// per-process secret is generated (tokens will not survive a restart); callers
// should require a fixed secret in production / when guests are disabled.
func NewTokenService(secret string, ttl time.Duration) *TokenService {
	b := []byte(secret)
	if len(b) == 0 {
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		b = []byte(hex.EncodeToString(buf))
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &TokenService{secret: b, ttl: ttl}
}

// Issue returns a signed JWT for username.
func (t *TokenService) Issue(username string) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   username,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(t.ttl)),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(t.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

// Verify validates a token's signature and expiry and returns the username.
func (t *TokenService) Verify(tokenString string) (string, error) {
	claims := &jwt.RegisteredClaims{}
	tok, err := jwt.ParseWithClaims(tokenString, claims, func(tok *jwt.Token) (any, error) {
		if _, ok := tok.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", tok.Header["alg"])
		}
		return t.secret, nil
	})
	if err != nil || !tok.Valid {
		return "", fmt.Errorf("verify token: %w", ErrInvalidToken)
	}
	if claims.Subject == "" {
		return "", fmt.Errorf("empty subject: %w", ErrInvalidToken)
	}
	return claims.Subject, nil
}
