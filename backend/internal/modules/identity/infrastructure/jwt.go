package infrastructure

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/datebite/backend/internal/platform/clock"
	"github.com/golang-jwt/jwt/v5"
)

type JWTTokenManager struct {
	accessSecret []byte
	accessTTL    time.Duration
	clock        clock.Clock
}

func NewJWTTokenManager(accessSecret string, accessTTL time.Duration, clk clock.Clock) *JWTTokenManager {
	return &JWTTokenManager{
		accessSecret: []byte(accessSecret),
		accessTTL:    accessTTL,
		clock:        clk,
	}
}

func (m *JWTTokenManager) GenerateAccessToken(userID string) (string, error) {
	now := m.clock.Now()
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    "datebite-api",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.accessSecret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

func (m *JWTTokenManager) VerifyAccessToken(tokenString string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.accessSecret, nil
	}, jwt.WithTimeFunc(m.clock.Now))
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid || claims.Subject == "" {
		return "", errors.New("invalid access token claims")
	}
	return claims.Subject, nil
}

func (m *JWTTokenManager) GenerateRefreshToken() (string, string, error) {
	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	raw := base64.RawURLEncoding.EncodeToString(rawBytes)
	return raw, m.HashRefreshToken(raw), nil
}

func (m *JWTTokenManager) HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
