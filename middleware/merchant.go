package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
	"app/services/tenancy"
)

// MerchantMember exige que el usuario tenga un rol en algún comercio.
func MerchantMember(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	if _, err := tenancy.CurrentMerchant(r, user); err != nil {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
