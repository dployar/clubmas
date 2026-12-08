package beneficiary

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/benefits"
)

// BenefitsIndex muestra el catálogo con todos los filtros aplicados.
func BenefitsIndex(r *web.Request) *web.Response {
	filters, err := benefits.NewFilters(r.URL.Query())
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	results, err := benefits.Search(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().OrderBy("sort_order").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	merchants, err := model.Query[models.Merchant]().WhereEq("status", models.MerchantActive).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cities, err := db.Table("merchant_branches").Distinct().OrderBy("city").Pluck[string](r, "city")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Beneficiary/Benefits/Index", inertia.Props{
		"benefits":   results,
		"categories": categories,
		"merchants":  merchants,
		"cities":     cities,
		"filters":    filters,
	})
}

// BenefitsShow muestra el detalle de un beneficio disponible.
func BenefitsShow(r *web.Request) *web.Response {
	benefit, err := model.FromRoute[models.Benefit](r, "benefit")
	if err != nil {
		return web.Fail(err)
	}

	benefit, err = model.Query[models.Benefit]().
		WhereEq("id", benefit.ID).
		With("merchant", "category").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	merchantActive := benefit.Merchant != nil && benefit.Merchant.IsActive()
	if !benefits.Visible(&benefit, merchantActive, date.Now(r)) {
		return web.Abort(http.StatusNotFound)
	}

	branches, err := branchesFor(r, benefit.ID)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	isFavorite, err := benefits.IsFavorite(r, user.ID, benefit.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Beneficiary/Benefits/Show", inertia.Props{
		"benefit":    benefit,
		"branches":   branches,
		"isFavorite": isFavorite,
	})
}

func branchesFor(r *web.Request, benefitID int64) ([]models.MerchantBranch, error) {
	links, err := model.Query[models.BenefitBranch]().
		WhereEq("benefit_id", benefitID).
		With("branch").
		Get(r)
	if err != nil {
		return nil, err
	}

	branches := make([]models.MerchantBranch, 0, len(links))
	for _, link := range links {
		if link.Branch != nil {
			branches = append(branches, *link.Branch)
		}
	}

	return branches, nil
}
