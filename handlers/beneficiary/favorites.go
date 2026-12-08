package beneficiary

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/benefits"
)

// FavoritesIndex muestra los beneficios guardados por el beneficiario.
func FavoritesIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	favorites, err := db.Table("favorites").
		WhereEq("user_id", user.ID).
		OrderByDesc("benefit_id").
		Get[models.Favorite](r)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(favorites))
	for _, favorite := range favorites {
		ids = append(ids, favorite.BenefitID)
	}

	saved := []models.Benefit{}
	if len(ids) > 0 {
		saved, err = model.Query[models.Benefit]().
			WhereIn("id", ids).
			With("merchant", "category").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Beneficiary/Favorites", inertia.Props{
		"benefits": saved,
	})
}

// FavoritesStore guarda un beneficio.
func FavoritesStore(r *web.Request) *web.Response {
	benefit, err := model.FromRoute[models.Benefit](r, "benefit")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if err := benefits.AddFavorite(r, user.ID, benefit.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// FavoritesDestroy quita un beneficio guardado.
func FavoritesDestroy(r *web.Request) *web.Response {
	benefit, err := model.FromRoute[models.Benefit](r, "benefit")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if err := benefits.RemoveFavorite(r, user.ID, benefit.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
