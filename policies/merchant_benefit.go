package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/services/tenancy"
)

// ManageMerchantBenefit permite administrar los beneficios del comercio.
func ManageMerchantBenefit(merchant *models.Merchant) auth.Ability[models.User] {
	return merchantAdminAbility(merchant)
}

// ManageMerchantProfile permite editar perfil, sucursales y operadores.
func ManageMerchantProfile(merchant *models.Merchant) auth.Ability[models.User] {
	return merchantAdminAbility(merchant)
}

func merchantAdminAbility(merchant *models.Merchant) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsSuperadmin {
			return auth.Allow(true)
		}
		if merchant == nil {
			return auth.Allow(false)
		}

		allowed, err := tenancy.HasRoleInMerchant(ctx, user.ID, merchant.ID, "merchant_admin")
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}
