package billing

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/tenancy"
)

const (
	// InitialPricePerMember es la tarifa inicial en guaraníes.
	InitialPricePerMember int64 = 10000
	trialDays                   = 30
)

var (
	// ErrInvalidTransition indica un cambio de estado no permitido.
	ErrInvalidTransition = errors.New("la suscripción no admite ese cambio de estado")
)

// Ensure devuelve la suscripción de la organización, creándola pendiente si falta.
func Ensure(ctx context.Context, organizationID int64) (*models.Subscription, error) {
	subscription, err := model.Query[models.Subscription]().WhereEq("organization_id", organizationID).First(ctx)
	if db.IsNotFound(err) {
		created := models.Subscription{
			OrganizationID: organizationID,
			Status:         models.SubscriptionPending,
			CutoffDay:      1,
		}
		if err := model.Create(ctx, &created); err != nil {
			return nil, err
		}
		return &created, nil
	}
	if err != nil {
		return nil, err
	}

	return &subscription, nil
}

// EnableTrial habilita el servicio y comienza la prueba de 30 días.
func EnableTrial(ctx context.Context, subscription *models.Subscription, actor *models.User, ip string) error {
	if !subscription.CanTransitionTo(models.SubscriptionTrialing) {
		return ErrInvalidTransition
	}

	now := date.Now(ctx)
	ends := now.AddDate(0, 0, trialDays)
	if err := model.Update(ctx, subscription, db.Values{
		"status":           models.SubscriptionTrialing,
		"trial_started_at": now,
		"trial_ends_at":    ends,
	}); err != nil {
		return err
	}

	return audit(ctx, actor, "subscription.trial_started", subscription.ID, ip)
}

// AcceptCommercial registra la aceptación comercial, la tarifa acordada y el
// inicio del primer período pago.
func AcceptCommercial(ctx context.Context, subscription *models.Subscription, actor *models.User, ip string) error {
	if !subscription.CanTransitionTo(models.SubscriptionActive) {
		return ErrInvalidTransition
	}

	now := date.Now(ctx)

	kind := ""
	program, err := model.Query[models.BenefitProgram]().
		WhereEq("organization_id", subscription.OrganizationID).
		OrderBy("id").
		First(ctx)
	if err == nil {
		kind = program.Kind
	} else if !db.IsNotFound(err) {
		return err
	}

	price, err := PricePerMember(ctx, subscription.OrganizationID, kind, now)
	if err != nil {
		return err
	}

	billingStart := FirstBillingStart(subscription.CutoffDay, subscription.TrialEndsAt, now)

	if err := model.Update(ctx, subscription, db.Values{
		"status":                    models.SubscriptionActive,
		"commercial_acceptance_at":  now,
		"accepted_by":               actor.ID,
		"accepted_price_per_member": price,
		"billing_starts_on":         billingStart,
	}); err != nil {
		return err
	}

	return audit(ctx, actor, "subscription.commercial_accepted", subscription.ID, ip)
}

// FirstBillingStart devuelve el primer día de corte que inicia el primer período
// pago. Si la aceptación es temprana, es el primer corte igual o posterior al fin
// de la prueba; si es tardía, el siguiente corte estrictamente posterior a la
// aceptación. No hay prorrateo ni cobro retroactivo.
func FirstBillingStart(cutoffDay int, trialEndsAt *time.Time, acceptedAt time.Time) time.Time {
	reference := acceptedAt
	late := true
	if trialEndsAt != nil && !acceptedAt.After(*trialEndsAt) {
		reference = *trialEndsAt
		late = false
	}

	start, _ := periodWindow(cutoffDay, reference)

	if late {
		if !start.After(reference) {
			start = start.AddDate(0, 1, 0)
		}
	} else if start.Before(reference) {
		start = start.AddDate(0, 1, 0)
	}

	return start
}

// Suspend bloquea temporalmente una suscripción.
func Suspend(ctx context.Context, subscription *models.Subscription, actor *models.User, ip string) error {
	if !subscription.CanTransitionTo(models.SubscriptionSuspended) {
		return ErrInvalidTransition
	}

	if err := model.Update(ctx, subscription, db.Values{"status": models.SubscriptionSuspended}); err != nil {
		return err
	}

	return audit(ctx, actor, "subscription.suspended", subscription.ID, ip)
}

// Reactivate vuelve a activar una suscripción suspendida.
func Reactivate(ctx context.Context, subscription *models.Subscription, actor *models.User, ip string) error {
	if !subscription.CanTransitionTo(models.SubscriptionActive) {
		return ErrInvalidTransition
	}

	if err := model.Update(ctx, subscription, db.Values{"status": models.SubscriptionActive}); err != nil {
		return err
	}

	return audit(ctx, actor, "subscription.reactivated", subscription.ID, ip)
}

// Cancel cierra definitivamente una suscripción.
func Cancel(ctx context.Context, subscription *models.Subscription, actor *models.User, ip string) error {
	if !subscription.CanTransitionTo(models.SubscriptionCancelled) {
		return ErrInvalidTransition
	}

	if err := model.Update(ctx, subscription, db.Values{"status": models.SubscriptionCancelled}); err != nil {
		return err
	}

	return audit(ctx, actor, "subscription.cancelled", subscription.ID, ip)
}

// PricePerMember elige la tarifa vigente más específica para la organización.
func PricePerMember(ctx context.Context, organizationID int64, programKind string, at time.Time) (int64, error) {
	plans, err := model.Query[models.PricingPlan]().Get(ctx)
	if err != nil {
		return 0, err
	}

	best := InitialPricePerMember
	specificity := 0
	var bestStart *time.Time
	for i := range plans {
		plan := &plans[i]
		if !plan.IsCurrent(at) {
			continue
		}
		if plan.OrganizationID != nil && *plan.OrganizationID != organizationID {
			continue
		}
		if plan.BenefitProgramKind != nil && *plan.BenefitProgramKind != programKind {
			continue
		}

		score := 1
		if plan.BenefitProgramKind != nil {
			score += 2
		}
		if plan.OrganizationID != nil {
			score += 4
		}
		newer := plan.StartsAt != nil && (bestStart == nil || plan.StartsAt.After(*bestStart))
		if score > specificity || (score == specificity && newer) {
			specificity = score
			best = plan.PricePerMember
			bestStart = plan.StartsAt
		}
	}

	return best, nil
}

func audit(ctx context.Context, actor *models.User, action string, subscriptionID int64, ip string) error {
	if actor == nil {
		return nil
	}

	return tenancy.Write(ctx, &actor.ID, action, "subscription", subscriptionID, map[string]any{}, ip)
}
