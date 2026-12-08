package organization

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/tenancy"
)

// Dashboard muestra el panel mínimo de la institución actual.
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

	return inertia.Render("Organization/Dashboard", inertia.Props{
		"organization":       organization,
		"members":            members,
		"activeMembers":      activeMembers,
		"pendingRequests":    pendingRequests,
		"pendingInvitations": pendingInvitations,
	})
}
