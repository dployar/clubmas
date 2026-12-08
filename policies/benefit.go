package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ReviewBenefits permite aprobar, rechazar y moderar beneficios.
func ReviewBenefits() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsSuperadmin)
	}
}

// ManageBenefits permite administrar los beneficios de un comercio.
func ManageBenefits(_ *models.Benefit) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsSuperadmin || user.HasRole("merchant_admin"))
	}
}
