package admin

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/services/avatars"
	"app/services/billing"
)

// SubscriptionsIndex lista las organizaciones y su estado de suscripción.
func SubscriptionsIndex(r *web.Request) *web.Response {
	organizations, err := model.Query[models.Organization]().OrderBy("trade_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	subscriptions, err := model.Query[models.Subscription]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	byOrganization := make(map[int64]models.Subscription, len(subscriptions))
	for _, subscription := range subscriptions {
		byOrganization[subscription.OrganizationID] = subscription
	}

	now := date.Now(r)
	rows := make([]map[string]any, 0, len(organizations))
	organizationIDs := make([]int64, 0, len(organizations))
	for _, organization := range organizations {
		organizationIDs = append(organizationIDs, organization.ID)
	}
	termsByOrganization, err := billing.ResolveMany(r, organizationIDs, now)
	if err != nil {
		return web.Fail(err)
	}

	for _, organization := range organizations {
		subscription, ok := byOrganization[organization.ID]
		terms := termsByOrganization[organization.ID]

		row := map[string]any{
			"organization": organization,
			"subscription": nil,
			"status":       models.SubscriptionPending,
			"enabled":      false,
			"terms":        terms,
			"avatar": services.From(r).Avatars().Build(avatars.Target{
				Kind: avatars.KindOrganization,
				ID:   organization.ID,
				Name: organization.TradeName,
			}, avatars.PublicIDOf(organization.AvatarPublicID)),
		}
		if ok {
			row["subscription"] = subscription
			row["status"] = subscription.EffectiveStatus(now)
			row["enabled"] = subscription.IsEnabled(now)
		}
		rows = append(rows, row)
	}

	plans, err := model.Query[models.PricingPlan]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	globalTerms, err := billing.ResolveOrganization(r, 0, now)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Subscriptions/Index", inertia.Props{
		"rows":        rows,
		"plans":       plans,
		"globalTerms": globalTerms,
	})
}

// SubscriptionsEnable habilita el servicio y comienza la prueba de 30 días.
func SubscriptionsEnable(r *web.Request) *web.Response {
	return subscriptionAction(r, "trial")
}

// SubscriptionsAccept registra la aceptación comercial.
func SubscriptionsAccept(r *web.Request) *web.Response {
	return subscriptionAction(r, "accept")
}

func SubscriptionsRenew(r *web.Request) *web.Response {
	return subscriptionAction(r, "renew")
}

func SubscriptionsReactivate(r *web.Request) *web.Response {
	return subscriptionAction(r, "reactivate")
}

// SubscriptionsSuspend suspende la suscripción.
func SubscriptionsSuspend(r *web.Request) *web.Response {
	return subscriptionAction(r, "suspend")
}

// SubscriptionsCancel cancela la suscripción.
func SubscriptionsCancel(r *web.Request) *web.Response {
	return subscriptionAction(r, "cancel")
}

// SubscriptionsAnnualPayment registra el pago anticipado completo del período
// anual y habilita el descuento configurado.
func SubscriptionsAnnualPayment(r *web.Request) *web.Response {
	organization, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	subscription, err := billing.Ensure(r, organization.ID)
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r.Context())
	if err := billing.SetBillingInterval(r, subscription, models.BillingIntervalAnnual, actor, r.IP()); err != nil {
		return web.Abort(http.StatusConflict)
	}
	if err := billing.RecordAnnualPayment(r, subscription, actor, r.IP()); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Pago anual registrado.")
	return web.RedirectRoute("admin.subscriptions")
}

func subscriptionAction(r *web.Request, action string) *web.Response {
	organization, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	subscription, err := billing.Ensure(r, organization.ID)
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r.Context())
	switch action {
	case "trial":
		err = billing.EnableTrial(r, subscription, actor, r.IP())
	case "accept":
		err = billing.AcceptCommercial(r, subscription, actor, r.IP())
	case "renew":
		if subscription.ContractEndsOn == nil {
			return web.Abort(http.StatusConflict)
		}
		end := billing.AddMonthsAnchored(*subscription.ContractEndsOn, billing.AnnualMonths(subscription))
		_, err = billing.RenewSubscription(r, subscription, end, actor, "renovación firmada", nil, date.Now(r), r.IP())
	case "reactivate":
		err = billing.Reactivate(r, subscription, actor, r.IP())
	case "suspend":
		err = billing.Suspend(r, subscription, actor, r.IP())
	case "cancel":
		err = billing.Cancel(r, subscription, actor, r.IP())
	}
	if err != nil {
		if errors.Is(err, billing.ErrInvalidTransition) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}

	r.Session().Flash("status", "Suscripción actualizada.")
	return web.RedirectRoute("admin.subscriptions")
}
