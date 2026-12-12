package admin

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func BenefitsIndex(r *web.Request) *web.Response {
	query := model.Query[models.Benefit]().OrderByDesc("created_at")
	if status := r.URL.Query().Get("status"); status != "" {
		query = query.WhereEq("status", status)
	}

	benefits, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Benefits/Review", inertia.Props{"benefits": benefits, "benefit": nil})
}

func BenefitsShow(r *web.Request) *web.Response {
	benefit, err := model.FromRoute[models.Benefit](r, "benefit")
	if err != nil {
		return web.Fail(err)
	}

	benefits, err := model.Query[models.Benefit]().WhereEq("id", benefit.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Benefits/Review", inertia.Props{"benefits": benefits, "benefit": benefit})
}

func BenefitsApprove(r *web.Request) *web.Response {
	return changeBenefitStatus(r, models.BenefitPublished, "benefit.approved")
}

func BenefitsReject(r *web.Request) *web.Response {
	return changeBenefitStatus(r, models.BenefitRejected, "benefit.rejected")
}

func BenefitsSuspend(r *web.Request) *web.Response {
	return changeBenefitStatus(r, models.BenefitSuspended, "benefit.suspended")
}

func BenefitsReactivate(r *web.Request) *web.Response {
	return changeBenefitStatus(r, models.BenefitPublished, "benefit.reactivated")
}

func changeBenefitStatus(r *web.Request, status, action string) *web.Response {
	benefit, err := model.FromRoute[models.Benefit](r, "benefit")
	if err != nil {
		return web.Fail(err)
	}

	if !benefit.CanTransitionTo(status) {
		return web.Abort(http.StatusConflict)
	}

	values := db.Values{"status": status}
	if status == models.BenefitPublished {
		user := models.CurrentUser(r)
		values["approved_by"] = user.ID
		values["approved_at"] = date.Now(r)
	}

	if err := model.Update(r, &benefit, values); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, action, "benefit", benefit.ID, map[string]any{"status": status}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.benefits.show", "benefit", benefit.ID)
}
