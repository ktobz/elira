// Package token issues and verifies short-lived access tokens. Refresh tokens
// are opaque random values hashed at rest by the auth domain; they are never
// represented as JWTs.
package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	issuer   = "elira"
	audience = "elira-app"
)

type Claims struct {
	DeviceID string `json:"dev"`
	jwt.RegisteredClaims
}

type Identity struct {
	UserID   uuid.UUID
	DeviceID string
	TokenID  string
}

type Manager struct {
	keys     [][]byte
	accessTTL time.Duration
}

func NewManager(keys [][]byte, accessTTL time.Duration) (*Manager, error) {
	if len(keys) == 0 {
		return nil, errors.New("token: at least one signing key required")
	}
	if accessTTL <= 0 {
		return nil, errors.New("token: access ttl must be positive")
	}
	return &Manager{keys: keys, accessTTL: accessTTL}, nil
}

func (m *Manager) IssueAccess(userID uuid.UUID, deviceID string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(m.accessTTL)
	claims := Claims{
		DeviceID: deviceID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-30 * time.Second)),
			ID:        uuid.NewString(),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(m.keys[0])
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return signed, exp, nil
}

// Parse accepts any key in the rotation set, so old tokens remain valid while a
// new key signs fresh ones.
func (m *Manager) Parse(raw string) (Identity, error) {
	var lastErr error
	for _, key := range m.keys {
		var claims Claims
		_, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (any, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method %q", t.Method.Alg())
			}
			return key, nil
		},
			jwt.WithIssuer(issuer),
			jwt.WithAudience(audience),
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithExpirationRequired(),
		)
		if err != nil {
			lastErr = err
			continue
		}
		uid, err := uuid.Parse(claims.Subject)
		if err != nil {
			return Identity{}, fmt.Errorf("invalid subject: %w", err)
		}
		return Identity{UserID: uid, DeviceID: claims.DeviceID, TokenID: claims.ID}, nil
	}
	return Identity{}, fmt.Errorf("parse access token: %w", lastErr)
}
