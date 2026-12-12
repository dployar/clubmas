package coupons

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// Party agrupa los datos visibles del empleado en la validación.
// El WhatsApp solo se completa cuando el cupón es válido para el comercio.
type Party struct {
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Organization string `json:"organization"`
	MembershipID int64  `json:"membership_id"`
	MembershipOK bool   `json:"membership_active"`
}

// Enrich completa los datos del empleado y su empresa desde la membresía del cupón.
func Enrich(ctx context.Context, coupon *models.Coupon) (Party, error) {
	party := Party{}

	membership := coupon.OrganizationMembership
	if membership == nil {
		found, err := model.Query[models.OrganizationMembership]().Find(ctx, coupon.OrganizationMembershipID)
		if err != nil {
			return party, err
		}
		membership = &found
	}

	party.MembershipID = membership.ID
	party.MembershipOK = membership.IsActive()

	user := membership.User
	if user == nil && membership.UserID != nil {
		found, err := model.Query[models.User]().Find(ctx, *membership.UserID)
		if err != nil {
			return party, err
		}
		user = &found
	}
	if user != nil {
		party.Name = user.Name
		party.Phone = phoneOf(user)
	}

	organization := membership.Organization
	if organization == nil {
		found, err := model.Query[models.Organization]().Find(ctx, membership.OrganizationID)
		if err != nil {
			return party, err
		}
		organization = &found
	}
	party.Organization = organization.TradeName

	return party, nil
}

func phoneOf(user *models.User) string {
	if user == nil || user.Phone == nil {
		return ""
	}

	return *user.Phone
}
