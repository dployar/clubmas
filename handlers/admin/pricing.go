package admin

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/billing"
)

// PricingForm es la versión de tarifa que carga el superadministrador.
type PricingForm struct {
	PricePerMember        int64  `json:"price_per_member"`
	MinimumFee            int64  `json:"minimum_fee"`
	IncludedMembers       int    `json:"included_members"`
	AnnualDiscountPercent int    `json:"annual_discount_percent"`
	ProtectionMonths      int    `json:"protection_months"`
	Currency              string `json:"currency"`
	BenefitProgramKind    string `json:"benefit_program_kind"`
	StartsAt              string `json:"starts_at"`
	Notes                 string `json:"notes"`
}

func (f *PricingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PricePerMember, rule.Min(0)),
		rule.Field(&f.MinimumFee, rule.Min(0)),
		rule.Field(&f.IncludedMembers, rule.Min(0)),
		rule.Field(&f.AnnualDiscountPercent, rule.Between(10, 100)),
		rule.Field(&f.ProtectionMonths, rule.Between(12, 60)),
		rule.Field(&f.Currency, rule.In(models.PlanCurrencyPYG)),
		rule.Field(&f.BenefitProgramKind, rule.In("", models.ProgramEmployees, models.ProgramCustomers, models.ProgramPartners)),
		rule.Field(&f.Notes, rule.Max(500)),
	)
}

// PricingGlobalStore crea una versión de tarifa global.
func PricingGlobalStore(r *web.Request) *web.Response {
	return pricingStore(r, nil)
}

// PricingStore crea una versión de tarifa para la organización.
func PricingStore(r *web.Request) *web.Response {
	organization, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	return pricingStore(r, &organization.ID)
}

func pricingStore(r *web.Request, organizationID *int64) *web.Response {
	form, err := r.Validate[PricingForm]()
	if err != nil {
		return web.Fail(err)
	}

	if message := validateAmounts(&form, organizationID); message != "" {
		return web.Invalid("minimum_fee", message)
	}

	plan := models.PricingPlan{
		OrganizationID:        organizationID,
		PricePerMember:        form.PricePerMember,
		MinimumFee:            form.MinimumFee,
		IncludedMembers:       form.IncludedMembers,
		AnnualDiscountPercent: form.AnnualDiscountPercent,
		ProtectionMonths:      form.ProtectionMonths,
		Currency:              form.Currency,
	}
	if kind := strings.TrimSpace(form.BenefitProgramKind); kind != "" {
		plan.BenefitProgramKind = &kind
	}
	if notes := strings.TrimSpace(form.Notes); notes != "" {
		plan.Notes = &notes
	}

	if startsAt, ok := parseStartsAt(r, form.StartsAt); ok {
		plan.StartsAt = &startsAt
	} else if strings.TrimSpace(form.StartsAt) != "" {
		return web.Invalid("starts_at", "La fecha de vigencia debe tener el formato AAAA-MM-DD.")
	}

	actor := models.CurrentUser(r.Context())
	if err := billing.CreatePlan(r, &plan, actor, strings.TrimSpace(form.Notes), r.IP()); err != nil {
		if errors.Is(err, billing.ErrOverlappingPlan) {
			return web.Abort(http.StatusConflict)
		}
		if errors.Is(err, billing.ErrInvalidTerms) {
			return web.Invalid("annual_discount_percent", "Las condiciones de la tarifa no son válidas.")
		}
		return web.Fail(err)
	}

	r.Session().Flash("status", "Tarifa actualizada.")
	return web.RedirectRoute("admin.subscriptions")
}

// PricingEnd finaliza una versión vigente sin editar sus valores.
func PricingEnd(r *web.Request) *web.Response {
	plan, err := model.FromRoute[models.PricingPlan](r, "plan")
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r.Context())
	if err := billing.EndPlan(r, &plan, actor, "Finalizada por el superadministrador", r.IP()); err != nil {
		if errors.Is(err, billing.ErrOverlappingPlan) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}

	r.Session().Flash("status", "Tarifa finalizada.")
	return web.RedirectRoute("admin.subscriptions")
}

// PricingHistory muestra las versiones de tarifa paginadas.
func PricingHistory(r *web.Request) *web.Response {
	plans, err := billing.PlanHistoryQuery().Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Subscriptions/History", inertia.Props{
		"plans": plans,
	})
}

// validateAmounts exige importes coherentes: la tarifa global no puede ser
// gratuita; los acuerdos particulares sí pueden pactar cero.
func validateAmounts(form *PricingForm, organizationID *int64) string {
	if organizationID == nil && (form.MinimumFee <= 0 || form.PricePerMember <= 0) {
		return "La tarifa global necesita un mínimo y un precio por colaborador positivos."
	}

	return ""
}

func parseStartsAt(r *web.Request, value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return date.Now(r), true
	}

	now := date.Now(r)
	if parsed, err := time.ParseInLocation("2006-01-02", value, now.Location()); err == nil {
		return parsed, true
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed, true
	}

	return time.Time{}, false
}
