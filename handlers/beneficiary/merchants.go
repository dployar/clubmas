package beneficiary

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// MerchantsShow muestra la ficha pública de un comercio aliado.
func MerchantsShow(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}
	if !merchant.IsActive() {
		return web.Abort(http.StatusNotFound)
	}

	branches, err := model.Query[models.MerchantBranch]().
		WhereEq("merchant_id", merchant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	available, err := availableBenefits(r).WhereEq("merchant_id", merchant.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Beneficiary/Merchants/Show", inertia.Props{
		"merchant": merchant,
		"branches": branches,
		"benefits": available,
	})
}
