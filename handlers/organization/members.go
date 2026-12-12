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
	pagehelpers "app/services/pagination"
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
		OrderBy("email").
		OrderBy("id")

	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search != "" {
		query = query.WhereLike("email", "%"+search+"%", false)
	}
	if status := r.URL.Query().Get("status"); status != "" {
		query = query.WhereEq("status", status)
	}

	page := pagehelpers.Page(r, 0, r.URL.Query().Get("cursor"))

	rowPage, err := query.Select("id", "email").
		CursorPaginate[pagehelpers.IDRow](r, page)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(rowPage.Items()))
	for _, row := range rowPage.Items() {
		ids = append(ids, row.ID)
	}

	ordered := make([]models.OrganizationMembership, 0, len(ids))
	if len(ids) > 0 {
		loaded, err := model.Query[models.OrganizationMembership]().WhereIn("id", ids).With("user").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		byID := make(map[int64]models.OrganizationMembership, len(loaded))
		for _, member := range loaded {
			byID[member.ID] = member
		}
		for _, id := range ids {
			if member, ok := byID[id]; ok {
				ordered = append(ordered, member)
			}
		}
	}

	return inertia.Render("Organization/Members/Index", inertia.Props{
		"organization": organization,
		"members":      ordered,
		"filters": map[string]string{
			"search": search,
			"status": r.URL.Query().Get("status"),
		},
		"next_cursor":     pagehelpers.CursorOf(rowPage.NextCursor()),
		"previous_cursor": pagehelpers.CursorOf(rowPage.PreviousCursor()),
		"per_page":        rowPage.PerPage(),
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
