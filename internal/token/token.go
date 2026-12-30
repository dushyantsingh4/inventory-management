package token

import (
	"encoding/hex"
	"errors"
	"inventory-management/internal/role"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const AccessTokenTTL = 15 * time.Minute

type Manager struct {
	secret []byte
}

type Claims struct {
	Name  string        `json:"name"`
	Email string        `json:"email"`
	Role  role.UserRole `json:"role"`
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
	username string,
	email string,
	role role.UserRole,
) (string, error) {
	now := time.Now()

	claims := Claims{
		Name:  username,
		Email: email,
		Role:  role,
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

func (m *Manager) VerifyAccessToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
