package organization

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/billing"
	"app/services/tenancy"
)

// Subscription muestra la suscripción, tarifa y facturación de la institución.
func Subscription(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return web.Fail(err)
	}

	subscription, err := billing.Ensure(r, organization.ID)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	period, err := billing.OpenPeriod(r, subscription, now)
	if err != nil {
		return web.Fail(err)
	}

	periods, err := model.Query[models.BillingPeriod]().
		WhereEq("subscription_id", subscription.ID).
		OrderByDesc("starts_on").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	periodIDs := make([]int64, 0, len(periods))
	for _, item := range periods {
		periodIDs = append(periodIDs, item.ID)
	}

	records := []models.BillingRecord{}
	if len(periodIDs) > 0 {
		records, err = model.Query[models.BillingRecord]().
			WhereIn("billing_period_id", periodIDs).
			With("payments").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	kind := ""
	if program, err := model.Query[models.BenefitProgram]().WhereEq("organization_id", organization.ID).OrderBy("id").First(r); err == nil {
		kind = program.Kind
	}

	price, err := billing.PricePerMember(r, organization.ID, kind, now)
	if err != nil {
		return web.Fail(err)
	}

	terms, err := billing.ResolveOrganization(r, organization.ID, now)
	if err != nil {
		return web.Fail(err)
	}

	paginated, err := model.Query[models.BillingPeriod]().
		WhereEq("subscription_id", subscription.ID).
		OrderByDesc("starts_on").
		Paginate(r, r.PageNamed("periods", 20))
	if err != nil {
		return web.Fail(err)
	}

	paymentStatuses := make(map[int64]string, len(records))
	for i := range records {
		paymentStatuses[records[i].ID] = records[i].PaymentStatus()
	}

	capacity, err := billing.SubscriptionCapacitySummary(r, subscription, now)
	if err != nil {
		return web.Fail(err)
	}
	capacityChanges, err := model.Query[models.CapacityChange]().
		WhereEq("organization_id", organization.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lifecycleEvents, err := model.Query[models.SubscriptionLifecycleEvent]().
		WhereEq("subscription_id", subscription.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organization/Subscription", inertia.Props{
		"organization":     organization,
		"subscription":     subscription,
		"status":           subscription.EffectiveStatus(now),
		"contractualState": subscription.ContractualState(now),
		"accessState":      subscription.AccessState(now),
		"enabled":          subscription.IsEnabled(now),
		"price":            price,
		"terms":            terms,
		"protectedUntil":   subscription.ProtectedUntil,
		"period":           period,
		"periods":          paginated,
		"records":          records,
		"paymentStatuses":  paymentStatuses,
		"capacity":         capacity,
		"capacityChanges":  capacityChanges,
		"lifecycleEvents":  lifecycleEvents,
	})
}
