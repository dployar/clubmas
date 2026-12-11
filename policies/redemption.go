package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/services/tenancy"
)

// OperateMerchant permite validar y canjear cupones en un comercio.
func OperateMerchant(merchant *models.Merchant) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsSuperadmin {
			return auth.Allow(true)
		}
		if merchant == nil {
			return auth.Allow(false)
		}

		allowed, err := tenancy.HasRoleInMerchant(ctx, user.ID, merchant.ID, "merchant_admin", "merchant_operator")
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}
