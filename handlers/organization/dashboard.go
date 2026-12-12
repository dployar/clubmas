package organization

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/services/avatars"
	"app/services/billing"
	"app/services/tenancy"
)

// Dashboard muestra el panel de la institución actual.
func Dashboard(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.OrganizationMembership]().WhereEq("organization_id", organization.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	activeMembers, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organization.ID).
		WhereEq("status", models.MembershipActive).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	pendingRequests, err := model.Query[models.EnrollmentRequest]().
		WhereEq("organization_id", organization.ID).
		WhereEq("status", models.EnrollmentPending).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	pendingInvitations, err := model.Query[models.Invitation]().
		WhereEq("organization_id", organization.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	memberships, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organization.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	membershipIDs := make([]int64, 0, len(memberships))
	for _, membership := range memberships {
		membershipIDs = append(membershipIDs, membership.ID)
	}

	var usedCoupons int
	var totalSavings int64
	if len(membershipIDs) > 0 {
		usedCoupons, err = model.Query[models.Coupon]().
			WhereIn("organization_membership_id", membershipIDs).
			WhereEq("status", models.CouponUsed).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}

		totalSavings, err = db.Table("redemptions").
			Join("coupons", "coupons.id", "=", "redemptions.coupon_id").
			WhereIn("coupons.organization_membership_id", membershipIDs).
			Sum[int64](r, "redemptions.amount_saved")
		if err != nil {
			return web.Fail(err)
		}
	}

	subscription, err := billing.Ensure(r, organization.ID)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	period, err := billing.OpenPeriod(r, subscription, now)
	if err != nil {
		return web.Fail(err)
	}

	avatar := services.From(r).Avatars().Build(avatars.Target{
		Kind: avatars.KindOrganization,
		ID:   organization.ID,
		Name: organization.TradeName,
	}, avatars.PublicIDOf(organization.AvatarPublicID))

	return inertia.Render("Organization/Dashboard", inertia.Props{
		"avatar":             avatar,
		"organization":       organization,
		"members":            members,
		"activeMembers":      activeMembers,
		"pendingRequests":    pendingRequests,
		"pendingInvitations": pendingInvitations,
		"usedCoupons":        usedCoupons,
		"savings":            totalSavings,
		"subscription":       subscription,
		"subscriptionStatus": subscription.EffectiveStatus(now),
		"nextBillingDate":    period.EndsOn.AddDate(0, 0, 1),
	})
}
