package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/services/tenancy"
)

// RedirectAuthenticated saca a los usuarios ya autenticados de las pantallas
// de invitado (login, registro, recuperación) hacia el panel de su rol.
func RedirectAuthenticated(r *web.Request, next web.Next) *web.Response {
	if !auth.Check(r.Context()) {
		return next(r)
	}

	user := models.CurrentUser(r.Context())
	if user == nil {
		return next(r)
	}

	path, err := tenancy.DashboardPath(r.Context(), user)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path)
}
