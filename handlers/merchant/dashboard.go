package merchant

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/reports"
	"app/services/tenancy"
)

// Dashboard muestra el inicio del portal de comercio con sus indicadores.
func Dashboard(r *web.Request) *web.Response {
	merchant, err := tenancy.CurrentMerchant(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OperateMerchant(merchant)); err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	stats, err := reports.Merchant(r, merchant.ID, from, now)
	if err != nil {
		return web.Fail(err)
	}

	return renderWithCapabilities(r, "Merchant/Dashboard", merchant, inertia.Props{
		"merchant": merchant,
		"stats":    stats,
	})
}
