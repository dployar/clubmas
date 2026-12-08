package admin

import (
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type BranchForm struct {
	Name           string `json:"name"`
	Address        string `json:"address"`
	City           string `json:"city"`
	WeeklySchedule string `json:"weekly_schedule"`
}

func (f *BranchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Address, rule.Required, rule.Max(255)),
		rule.Field(&f.City, rule.Required, rule.Max(255)),
	)
}

func BranchesStore(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[BranchForm]()
	if err != nil {
		return web.Fail(err)
	}

	schedule, err := parseSchedule(form.WeeklySchedule)
	if err != nil {
		return web.Invalid("weekly_schedule", "El horario debe ser un objeto JSON válido.")
	}

	branch := models.MerchantBranch{
		MerchantID:     merchant.ID,
		Name:           form.Name,
		Address:        form.Address,
		City:           form.City,
		WeeklySchedule: schedule,
	}
	if err := model.Create(r, &branch); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "merchant_branch.created", "merchant_branch", branch.ID, map[string]any{"merchant_id": merchant.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.merchants.show", "merchant", merchant.ID)
}

func BranchesUpdate(r *web.Request) *web.Response {
	merchant, branch, err := branchFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[BranchForm]()
	if err != nil {
		return web.Fail(err)
	}

	schedule, err := parseSchedule(form.WeeklySchedule)
	if err != nil {
		return web.Invalid("weekly_schedule", "El horario debe ser un objeto JSON válido.")
	}

	if err := model.Update(r, &branch, db.Values{
		"name":            form.Name,
		"address":         form.Address,
		"city":            form.City,
		"weekly_schedule": schedule,
	}); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "merchant_branch.updated", "merchant_branch", branch.ID, map[string]any{"merchant_id": merchant.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.merchants.show", "merchant", merchant.ID)
}

func BranchesDestroy(r *web.Request) *web.Response {
	merchant, branch, err := branchFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &branch); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "merchant_branch.deleted", "merchant_branch", branch.ID, map[string]any{"merchant_id": merchant.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.merchants.show", "merchant", merchant.ID)
}

func branchFromRoute(r *web.Request) (models.Merchant, models.MerchantBranch, error) {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return models.Merchant{}, models.MerchantBranch{}, err
	}

	branch, err := model.FromRoute[models.MerchantBranch](r, "branch")
	if err != nil {
		return models.Merchant{}, models.MerchantBranch{}, err
	}
	if branch.MerchantID != merchant.ID {
		return models.Merchant{}, models.MerchantBranch{}, &db.NotFoundError{Table: "merchant_branches"}
	}

	return merchant, branch, nil
}

func parseSchedule(value string) (models.JSON, error) {
	if value == "" {
		return models.JSON{}, nil
	}

	schedule := models.JSON{}
	if err := json.Unmarshal([]byte(value), &schedule); err != nil {
		return nil, err
	}

	return schedule, nil
}
