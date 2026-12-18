package merchant

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/benefits"
	"app/services/businesshours"
	"app/services/tenancy"
)

type BenefitForm struct {
	CategoryID              int64   `json:"category_id"`
	Title                   string  `json:"title"`
	Description             string  `json:"description"`
	Type                    string  `json:"type"`
	RegularPrice            *int64  `json:"regular_price"`
	DiscountValue           *int64  `json:"discount_value"`
	PreferredPrice          *int64  `json:"preferred_price"`
	Conditions              string  `json:"conditions"`
	StartsAt                string  `json:"starts_at"`
	EndsAt                  string  `json:"ends_at"`
	WeeklySchedule          string  `json:"weekly_schedule"`
	CouponValidHours        int     `json:"coupon_valid_hours"`
	MaxRedemptionsPerMember *int    `json:"max_redemptions_per_member"`
	MaxRedemptionsPerDay    *int    `json:"max_redemptions_per_day"`
	Stock                   *int    `json:"stock"`
	NoAccumulation          bool    `json:"no_accumulation"`
	BranchIDs               []int64 `json:"branch_ids"`
}

func (f *BenefitForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoryID, rule.Required),
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Description, rule.Required),
		rule.Field(&f.Type, rule.Required, rule.In(
			models.BenefitPercentage,
			models.BenefitFixedAmount,
			models.BenefitPreferredPrice,
			models.BenefitPromotion,
			models.BenefitFree,
			models.BenefitCourtesy,
		)),
		rule.Field(&f.Conditions, rule.Required),
		rule.Field(&f.StartsAt, rule.Required, rule.Date),
		rule.Field(&f.EndsAt, rule.Required, rule.Date, rule.After(&f.StartsAt)),
		rule.Field(&f.CouponValidHours, rule.Min(1), rule.Max(720)),
		rule.Field(&f.BranchIDs, rule.Each(rule.Min(1))),
	)
}

func (f *BenefitForm) input(r *web.Request, schedule models.JSON) (benefits.MerchantBenefitInput, error) {
	location := time.Now().Location()
	startsAt, err := time.ParseInLocation("2006-01-02", f.StartsAt, location)
	if err != nil {
		return benefits.MerchantBenefitInput{}, err
	}
	endsAt, err := time.ParseInLocation("2006-01-02", f.EndsAt, location)
	if err != nil {
		return benefits.MerchantBenefitInput{}, err
	}
	endsAt = endsAt.Add(24*time.Hour - time.Nanosecond)

	return benefits.MerchantBenefitInput{
		CategoryID:              f.CategoryID,
		Title:                   strings.TrimSpace(f.Title),
		Description:             strings.TrimSpace(f.Description),
		Type:                    f.Type,
		RegularPrice:            f.RegularPrice,
		DiscountValue:           f.DiscountValue,
		PreferredPrice:          f.PreferredPrice,
		Conditions:              strings.TrimSpace(f.Conditions),
		StartsAt:                startsAt,
		EndsAt:                  endsAt,
		WeeklySchedule:          schedule,
		CouponValidHours:        f.CouponValidHours,
		MaxRedemptionsPerMember: f.MaxRedemptionsPerMember,
		MaxRedemptionsPerDay:    f.MaxRedemptionsPerDay,
		Stock:                   f.Stock,
		NoAccumulation:          f.NoAccumulation,
		BranchIDs:               f.BranchIDs,
	}, nil
}

// BenefitsIndex lista los beneficios del comercio.
func BenefitsIndex(r *web.Request) *web.Response {
	merchant, response := merchantForManager(r)
	if response != nil {
		return response
	}

	query := model.Query[models.Benefit]().WhereEq("merchant_id", merchant.ID).With("category").OrderByDesc("created_at")
	if status := r.URL.Query().Get("status"); status != "" {
		query = query.WhereEq("status", status)
	}

	list, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return renderWithCapabilities(r, "Merchant/Benefits/Index", merchant, inertia.Props{
		"merchant": merchant,
		"benefits": list,
		"filter":   r.URL.Query().Get("status"),
	})
}

// BenefitsCreate muestra el formulario de alta.
func BenefitsCreate(r *web.Request) *web.Response {
	merchant, response := merchantForManager(r)
	if response != nil {
		return response
	}

	return renderBenefitForm(r, merchant, nil)
}

// BenefitsStore crea un beneficio pendiente de aprobación.
func BenefitsStore(r *web.Request) *web.Response {
	merchant, response := merchantForManager(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[BenefitForm]()
	if err != nil {
		return web.Fail(err)
	}
	schedule, err := parseBenefitSchedule(form.WeeklySchedule)
	if err != nil {
		return web.Invalid("weekly_schedule", err.Error())
	}
	input, err := form.input(r, schedule)
	if err != nil {
		return web.Invalid("starts_at", "Ingresá fechas válidas.")
	}

	if _, err := benefits.CreateMerchantBenefit(r, merchant, input, models.CurrentUser(r.Context()), r.IP()); err != nil {
		if errors.Is(err, benefits.ErrInvalidBranch) {
			return web.Invalid("branch_ids", err.Error())
		}
		return web.Fail(err)
	}

	r.Session().Flash("status", "Beneficio enviado a revisión.")
	return web.RedirectRoute("merchant.benefits.index")
}

// BenefitsEdit muestra el formulario de edición.
func BenefitsEdit(r *web.Request) *web.Response {
	merchant, response := merchantForManager(r)
	if response != nil {
		return response
	}

	benefit, response := benefitOfMerchant(r, merchant)
	if response != nil {
		return response
	}

	return renderBenefitForm(r, merchant, &benefit)
}

// BenefitsUpdate edita un beneficio y lo devuelve a revisión.
func BenefitsUpdate(r *web.Request) *web.Response {
	merchant, response := merchantForManager(r)
	if response != nil {
		return response
	}

	benefit, response := benefitOfMerchant(r, merchant)
	if response != nil {
		return response
	}

	form, err := r.Validate[BenefitForm]()
	if err != nil {
		return web.Fail(err)
	}
	schedule, err := parseBenefitSchedule(form.WeeklySchedule)
	if err != nil {
		return web.Invalid("weekly_schedule", err.Error())
	}
	input, err := form.input(r, schedule)
	if err != nil {
		return web.Invalid("starts_at", "Ingresá fechas válidas.")
	}

	if err := benefits.UpdateMerchantBenefit(r, merchant, &benefit, input, models.CurrentUser(r.Context()), r.IP()); err != nil {
		if errors.Is(err, benefits.ErrInvalidBranch) {
			return web.Invalid("branch_ids", err.Error())
		}
		return web.Fail(err)
	}

	r.Session().Flash("status", "Beneficio actualizado y enviado a revisión.")
	return web.RedirectRoute("merchant.benefits.index")
}

// BenefitsSuspend suspende un beneficio propio.
func BenefitsSuspend(r *web.Request) *web.Response {
	merchant, response := merchantForManager(r)
	if response != nil {
		return response
	}

	benefit, response := benefitOfMerchant(r, merchant)
	if response != nil {
		return response
	}

	if err := benefits.SuspendMerchantBenefit(r, merchant, &benefit, models.CurrentUser(r.Context()), r.IP()); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Beneficio suspendido.")
	return web.RedirectRoute("merchant.benefits.index")
}

func renderBenefitForm(r *web.Request, merchant *models.Merchant, benefit *models.Benefit) *web.Response {
	categories, err := model.Query[models.Category]().OrderBy("sort_order").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	branches, err := model.Query[models.MerchantBranch]().WhereEq("merchant_id", merchant.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	selected := []int64{}
	if benefit != nil {
		links, err := model.Query[models.BenefitBranch]().WhereEq("benefit_id", benefit.ID).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, link := range links {
			selected = append(selected, link.BranchID)
		}
	}

	return renderWithCapabilities(r, "Merchant/Benefits/Form", merchant, inertia.Props{
		"merchant":         merchant,
		"benefit":          benefit,
		"categories":       categories,
		"branches":         branches,
		"selectedBranches": selected,
	})
}

func merchantForManager(r *web.Request) (*models.Merchant, *web.Response) {
	merchant, err := tenancy.CurrentMerchant(r, models.CurrentUser(r))
	if err != nil {
		return nil, web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageMerchantBenefit(merchant)); err != nil {
		return nil, web.Fail(err)
	}

	return merchant, nil
}

func benefitOfMerchant(r *web.Request, merchant *models.Merchant) (models.Benefit, *web.Response) {
	benefit, err := model.FromRoute[models.Benefit](r, "benefit")
	if err != nil {
		return models.Benefit{}, web.Fail(err)
	}
	if benefit.MerchantID != merchant.ID {
		return models.Benefit{}, web.Abort(http.StatusNotFound)
	}

	return benefit, nil
}

func parseBenefitSchedule(raw string) (models.JSON, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return businesshours.Parse(trimmed)
	}
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return businesshours.Parse(trimmed)
	}
	schedule := parseSchedule(trimmed)
	if len(schedule) == 0 {
		return businesshours.Parse(trimmed)
	}
	if err := businesshours.Validate(schedule); err != nil {
		return nil, err
	}
	return schedule, nil
}

func parseSchedule(raw string) models.JSON {
	schedule := models.JSON{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		day, hours, ok := strings.Cut(line, ":")
		if !ok {
			day, hours, ok = strings.Cut(line, "=")
		}
		if !ok {
			continue
		}

		day = strings.ToLower(strings.TrimSpace(day))
		hours = strings.TrimSpace(hours)
		if day != "" && hours != "" {
			schedule[day] = hours
		}
	}

	return schedule
}
