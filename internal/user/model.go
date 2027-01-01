package user

import (
	"inventory-management/internal/role"
	"time"
)

type User struct {
	ID           int           `json:"id" gorm:"primaryKey"`
	Username     string        `json:"username"`
	Email        string        `json:"email"`
	PasswordHash string        `json:"-"`
	Role         role.UserRole `json:"role"`
	CreatedAt    time.Time     `json:"createdAt"`
	UpdatedAt    time.Time     `json:"updatedAt"`
}
