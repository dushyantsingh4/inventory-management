package token

import (
	"encoding/hex"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const AccessTokenTTL = 15 * time.Minute

type Manager struct {
	secret []byte
}

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func NewManager(secret string) (*Manager, error) {
	key, err := hex.DecodeString(secret)

	if err != nil {
		return nil, errors.New("invalid JWT secret")
	}

	return &Manager{
		secret: key,
	}, nil
}

func (m *Manager) GenerateAccessToken(
	userID string,
	role string,
) (string, error) {
	now := time.Now()

	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    os.Getenv("APP_NAME"),
			Audience:  jwt.ClaimStrings{"inventory-api"},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(m.secret)
}
