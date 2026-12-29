package middleware

import (
	"context"
	"inventory-management/internal/token"
	"net/http"
	"strings"
)

type AuthMiddleware struct {
	manager *token.Manager
}

type contextKey string

const claimsKey contextKey = "claims"

func NewAuthMiddleware(m *token.Manager) *AuthMiddleware {
	return &AuthMiddleware{
		manager: m,
	}
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		token, found := strings.CutPrefix(authHeader, "Bearer ")

		if !found || strings.TrimSpace(token) == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		claims, err := m.manager.VerifyAccessToken(token)

		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(
			r.Context(),
			claimsKey,
			claims,
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetClaims(ctx context.Context) (*token.Claims, bool) {
	claims, ok := ctx.Value(claimsKey).(*token.Claims)
	return claims, ok
}
