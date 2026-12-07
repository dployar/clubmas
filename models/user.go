package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	IsSuperadmin    bool       `json:"is_superadmin"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// HasRole indica si el usuario tiene el rol dado (implementación por contexto de tenencia).
func (u *User) HasRole(roleName string) bool {
	// Se resuelve completamente en services/tenancy al validar la membresía del usuario.
	return false
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
