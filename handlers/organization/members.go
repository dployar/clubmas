package organization

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/memberships"
	"app/services/tenancy"
)

// MembersIndex lista y filtra los beneficiarios de la institución actual.
func MembersIndex(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organization.ID).
		With("user").
		OrderBy("email")

	search := strings.TrimSpace(r.URL.Query().Get("buscar"))
	if search != "" {
		query = query.WhereLike("email", "%"+search+"%", false)
	}
	if status := r.URL.Query().Get("estado"); status != "" {
		query = query.WhereEq("status", status)
	}

	members, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organization/Members/Index", inertia.Props{
		"organization": organization,
		"members":      members,
		"filters": map[string]string{
			"buscar": search,
			"estado": r.URL.Query().Get("estado"),
		},
	})
}

// MembersSuspend suspende una membresía de la institución actual.
func MembersSuspend(r *web.Request) *web.Response {
	return changeMembership(r, "Suspendida", memberships.Suspend)
}

// MembersActivate reactiva una membresía de la institución actual.
func MembersActivate(r *web.Request) *web.Response {
	return changeMembership(r, "Activa", memberships.Activate)
}

// MembersDeactivate desactiva una membresía de la institución actual.
func MembersDeactivate(r *web.Request) *web.Response {
	return changeMembership(r, "Desactivada", memberships.Deactivate)
}

func changeMembership(r *web.Request, label string, change func(ctx context.Context, membership *models.OrganizationMembership, actor *models.User, ip string) error) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	membership, err := model.FromRoute[models.OrganizationMembership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if membership.OrganizationID != organization.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := auth.Authorize(r, policies.ManageMembership(&membership)); err != nil {
		return web.Fail(err)
	}

	if err := change(r, &membership, models.CurrentUser(r), r.IP()); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Membresía "+label+".")
	return web.RedirectRoute("organization.members.index")
}
