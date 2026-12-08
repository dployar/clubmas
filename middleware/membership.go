package middleware

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// ActiveMembership deja pasar solo a beneficiarios con una membresía activa.
func ActiveMembership(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	memberships, err := model.Query[models.OrganizationMembership]().
		WhereEq("email", user.Email).
		WhereEq("status", models.MembershipActive).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(memberships) == 0 {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
