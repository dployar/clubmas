package admin

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type PricingPlanForm struct {
	PricePerMember     int64  `json:"price_per_member"`
	BenefitProgramKind string `json:"benefit_program_kind"`
}

func (f *PricingPlanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PricePerMember, rule.Required, rule.Min(1)),
		rule.Field(&f.BenefitProgramKind, rule.In("", models.ProgramEmployees, models.ProgramCustomers, models.ProgramPartners)),
	)
}

// PricingStore agrega una tarifa para la organización.
func PricingStore(r *web.Request) *web.Response {
	organization, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PricingPlanForm]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	plan := models.PricingPlan{
		OrganizationID: &organization.ID,
		PricePerMember: form.PricePerMember,
		StartsAt:       &now,
	}
	if kind := strings.TrimSpace(form.BenefitProgramKind); kind != "" {
		plan.BenefitProgramKind = &kind
	}

	if err := model.Create(r, &plan); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Tarifa registrada.")
	return web.RedirectRoute("admin.subscriptions")
}
