package middleware

import (
	"inventory-management/internal/role"
	"net/http"
	"slices"
)

func RequireRole(roles ...role.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := GetClaims(r.Context())

			if !ok || claims == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if !slices.Contains(roles, role.UserRole(claims.Role)) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})

	}
}

func AdminAccessRequired(next http.Handler) http.Handler {
	return RequireRole(role.RoleAdmin)(next)
}

func ManagerAccessRequired(next http.Handler) http.Handler {
	return RequireRole(role.RoleAdmin, role.RoleManager)(next)
}

func StaffAccessRequired(next http.Handler) http.Handler {
	return RequireRole(role.RoleAdmin, role.RoleManager, role.RoleStaff)(next)
}
