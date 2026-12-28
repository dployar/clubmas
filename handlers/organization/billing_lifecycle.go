package organization

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/billing"
	"app/services/tenancy"
)

type ExpandCapacityForm struct {
	Delta          int    `json:"delta"`
	Reason         string `json:"reason"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (f *ExpandCapacityForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Delta, rule.Required, rule.Min(1)),
		rule.Field(&f.Reason, rule.Max(255)),
		rule.Field(&f.IdempotencyKey, rule.Max(100)),
	)
}

func SubscriptionExpandCapacity(r *web.Request) *web.Response {
	organization, subscription, ok := managedSubscription(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	_ = organization
	form, err := r.Validate[ExpandCapacityForm]()
	if err != nil {
		return web.Fail(err)
	}
	var key *string
	if form.IdempotencyKey != "" {
		key = &form.IdempotencyKey
	}
	if _, _, err := billing.ExpandCapacity(r.Context(), subscription, form.Delta, models.CurrentUser(r.Context()), form.Reason, key, date.Now(r), r.IP()); err != nil {
		return web.Abortf(subscriptionErrorStatus(err), "%s", err.Error())
	}
	r.Session().Flash("status", "Capacidad ampliada.")
	return web.RedirectRoute("organization.subscription")
}

type ReduceCapacityForm struct {
	TargetAdditional int    `json:"target_additional"`
	EffectiveOn      string `json:"effective_on"`
	Reason           string `json:"reason"`
	IdempotencyKey   string `json:"idempotency_key"`
}

func (f *ReduceCapacityForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TargetAdditional, rule.Required, rule.Min(0)),
		rule.Field(&f.EffectiveOn, rule.Max(10)),
		rule.Field(&f.Reason, rule.Max(255)),
		rule.Field(&f.IdempotencyKey, rule.Max(100)),
	)
}

func SubscriptionReduceCapacity(r *web.Request) *web.Response {
	_, subscription, ok := managedSubscription(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[ReduceCapacityForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	effective := now
	if form.EffectiveOn != "" {
		parsed, err := time.Parse("2006-01-02", form.EffectiveOn)
		if err != nil {
			return web.Invalid("effective_on", "Fecha inválida (AAAA-MM-DD).")
		}
		effective = parsed
	} else {
		_, _, next := billing.SubscriptionPeriodWindow(subscription, now)
		effective = next
	}
	var key *string
	if form.IdempotencyKey != "" {
		key = &form.IdempotencyKey
	}
	if _, err := billing.ScheduleCapacityReduction(r.Context(), subscription, form.TargetAdditional, effective, models.CurrentUser(r.Context()), form.Reason, key, now, r.IP()); err != nil {
		return web.Abortf(subscriptionErrorStatus(err), "%s", err.Error())
	}
	r.Session().Flash("status", "Reducción programada para el próximo período.")
	return web.RedirectRoute("organization.subscription")
}

type CancelForm struct {
	Reason         string `json:"reason"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (f *CancelForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Max(255)),
		rule.Field(&f.IdempotencyKey, rule.Max(100)),
	)
}

func SubscriptionRequestCancel(r *web.Request) *web.Response {
	_, subscription, ok := managedSubscription(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[CancelForm]()
	if err != nil {
		return web.Fail(err)
	}
	var key *string
	if form.IdempotencyKey != "" {
		key = &form.IdempotencyKey
	}
	if _, err := billing.RequestCancellation(r.Context(), subscription, models.CurrentUser(r.Context()), form.Reason, key, date.Now(r), r.IP()); err != nil {
		return web.Abortf(subscriptionErrorStatus(err), "%s", err.Error())
	}
	r.Session().Flash("status", "Cancelación programada al finalizar el período contratado.")
	return web.RedirectRoute("organization.subscription")
}

func SubscriptionWithdrawCancel(r *web.Request) *web.Response {
	_, subscription, ok := managedSubscription(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[CancelForm]()
	if err != nil {
		return web.Fail(err)
	}
	var key *string
	if form.IdempotencyKey != "" {
		key = &form.IdempotencyKey
	}
	if _, err := billing.WithdrawCancellation(r.Context(), subscription, models.CurrentUser(r.Context()), form.Reason, key, date.Now(r), r.IP()); err != nil {
		return web.Abortf(subscriptionErrorStatus(err), "%s", err.Error())
	}
	r.Session().Flash("status", "Cancelación retirada.")
	return web.RedirectRoute("organization.subscription")
}

func managedSubscription(r *web.Request) (*models.Organization, *models.Subscription, bool) {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return nil, nil, false
	}
	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return nil, nil, false
	}
	subscription, err := billing.Ensure(r, organization.ID)
	if err != nil {
		return nil, nil, false
	}
	return organization, subscription, true
}

func subscriptionErrorStatus(err error) int {
	switch {
	case errors.Is(err, billing.ErrCapacityExceeded):
		return http.StatusUnprocessableEntity
	case errors.Is(err, billing.ErrInvalidCapacity), errors.Is(err, billing.ErrCancellationNotActive), errors.Is(err, billing.ErrInvalidTransition):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
