package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/golang-jwt/jwt/v5"
)

const (
	secretBytes = 32
	issuer      = "soundscout"
	audience    = "soundscout-api"
)

type Claims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

type manager struct {
	secret   []byte
	lifetime time.Duration
}

func NewManager(secret string, lifetime time.Duration) (*manager, error) {
	if len(secret) < secretBytes || lifetime <= 0 {
		return nil, errors.New("configure AUTH_JWT_SECRET with at least 32 bytes and a positive access lifetime")
	}
	return &manager{
		secret:   []byte(secret),
		lifetime: lifetime,
	}, nil
}

func (m *manager) Issue(userID int64, sessionID string) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.lifetime)),
		},
	}).SignedString(m.secret)
}

func (m *manager) Verify(value string) (int64, string, error) {
	claims := new(Claims)
	parsed, err := jwt.ParseWithClaims(value, claims, func(_ *jwt.Token) (any, error) {
		return m.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithIssuer(issuer), jwt.WithAudience(audience))
	if err != nil || !parsed.Valid {
		return 0, "", entity.ErrUnauthorized
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id <= 0 || claims.SessionID == "" {
		return 0, "", entity.ErrUnauthorized
	}
	return id, claims.SessionID, nil
}

func Random() string {
	value := make([]byte, secretBytes)
	_, _ = rand.Read(value)
	return hex.EncodeToString(value)
}

func Hash(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}
