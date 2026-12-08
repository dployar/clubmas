package beneficiary

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Home muestra el inicio del portal del beneficiario.
func Home(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	membership, err := membershipFor(r, user)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().OrderBy("sort_order").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	merchants, err := model.Query[models.Merchant]().
		WhereEq("status", models.MerchantActive).
		OrderBy("name").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	featured, err := availableBenefits(r).WhereEq("is_featured", true).Limit(6).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	latest, err := availableBenefits(r).OrderByDesc("created_at").Limit(6).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Beneficiary/Home", inertia.Props{
		"user":       user,
		"membership": membership,
		"categories": categories,
		"merchants":  merchants,
		"featured":   featured,
		"latest":     latest,
	})
}

func membershipFor(r *web.Request, user *models.User) (*models.OrganizationMembership, error) {
	membership, err := model.Query[models.OrganizationMembership]().
		WhereEq("email", user.Email).
		WhereEq("status", models.MembershipActive).
		With("organization", "benefit_program").
		First(r)
	if db.IsNotFound(err) {
		return nil, &db.NotFoundError{Table: "organization_memberships"}
	}
	if err != nil {
		return nil, err
	}

	return &membership, nil
}

func availableBenefits(r *web.Request) *model.Builder[models.Benefit] {
	now := date.Now(r)

	return model.Query[models.Benefit]().
		WhereEq("status", models.BenefitPublished).
		Where("starts_at", "<=", now).
		Where("ends_at", ">", now).
		With("merchant", "category").
		OrderByDesc("created_at")
}
