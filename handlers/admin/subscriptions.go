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
	for _, organization := range organizations {
		subscription, ok := byOrganization[organization.ID]
		row := map[string]any{
			"organization": organization,
			"subscription": nil,
			"status":       models.SubscriptionPending,
			"enabled":      false,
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

	return inertia.Render("Admin/Subscriptions/Form", inertia.Props{
		"rows":  rows,
		"plans": plans,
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

// SubscriptionsSuspend suspende la suscripción.
func SubscriptionsSuspend(r *web.Request) *web.Response {
	return subscriptionAction(r, "suspend")
}

// SubscriptionsCancel cancela la suscripción.
func SubscriptionsCancel(r *web.Request) *web.Response {
	return subscriptionAction(r, "cancel")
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
