package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ManageMerchants permite administrar comercios, sucursales y sus usuarios.
func ManageMerchants() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsSuperadmin)
	}
}

// ManageMerchant permite administrar un comercio concreto.
func ManageMerchant(_ *models.Merchant) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsSuperadmin)
	}
}
