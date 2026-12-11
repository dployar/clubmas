package policies

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/models"
)

// ViewCoupon permite ver, descargar el QR o cancelar un cupón propio.
func ViewCoupon(coupon *models.Coupon) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsSuperadmin {
			return auth.Allow(true)
		}
		if coupon == nil {
			return auth.Allow(false)
		}

		membership, err := model.Query[models.OrganizationMembership]().Find(ctx, coupon.OrganizationMembershipID)
		if err != nil {
			return err
		}

		ownsByID := membership.UserID != nil && *membership.UserID == user.ID
		ownsByEmail := strings.EqualFold(membership.Email, user.Email)

		return auth.Allow(ownsByID || ownsByEmail)
	}
}
