package merchant

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/tenancy"
)

// Dashboard muestra el inicio mínimo del portal de comercio.
func Dashboard(r *web.Request) *web.Response {
	merchant, err := tenancy.CurrentMerchant(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OperateMerchant(merchant)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Merchant/Dashboard", inertia.Props{"merchant": merchant})
}
