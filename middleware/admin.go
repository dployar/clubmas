package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
)

// Superadmin deja pasar solo a quienes pueden administrar la plataforma.
func Superadmin(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, policies.ManageMerchants()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
