package user

import (
	"inventory-management/internal/role"
	"time"
)

type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	Role         role.UserRole
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
