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
	// trialDays es la duración fija de la prueba gratuita.
	trialDays = 30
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
			BillingAnchor:  models.AnchorContractAnniv,
			RenewalMode:    models.RenewalExpressOnly,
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

// EnableTrial habilita el servicio y comienza la prueba de 30 días exactos.
func EnableTrial(ctx context.Context, subscription *models.Subscription, actor *models.User, ip string) error {
	if !subscription.CanTransitionTo(models.SubscriptionTrialing) || subscription.TrialConsumed {
		return ErrInvalidTransition
	}

	now := date.Now(ctx)
	ends := now.Add(trialDays * 24 * time.Hour)
	if err := model.Update(ctx, subscription, db.Values{
		"status":           models.SubscriptionTrialing,
		"trial_started_at": now,
		"trial_ends_at":    ends,
		"trial_consumed":   true,
	}); err != nil {
		return err
	}
	subscription.TrialConsumed = true
	subscription.TrialStartedAt = &now
	subscription.TrialEndsAt = &ends
	_ = recordLifecycleEvent(ctx, subscription, models.LifecycleTrialStarted, actor, "prueba de 30 días", now, &ends, nil, nil)

	return audit(ctx, actor, "subscription.trial_started", subscription.ID, ip)
}

// AcceptCommercial registra la aceptación comercial, la tarifa acordada y el
// inicio del primer período pago.
func AcceptCommercial(ctx context.Context, subscription *models.Subscription, actor *models.User, ip string) error {
	if subscription == nil || actor == nil {
		return ErrInvalidTransition
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		locked, err := model.Query[models.Subscription]().WhereEq("id", subscription.ID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		if err := acceptCommercial(tx, &locked, actor, ip); err != nil {
			return err
		}
		*subscription = locked
		return nil
	})
}

func acceptCommercial(ctx context.Context, subscription *models.Subscription, actor *models.User, ip string) error {
	if subscription.CommercialAcceptanceAt != nil || !subscription.CanTransitionTo(models.SubscriptionActive) {
		return ErrInvalidTransition
	}

	now := date.Now(ctx)
	acceptance, err := requireSubscriptionAcceptance(ctx, subscription, nil, now)
	if err != nil {
		return err
	}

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

	terms, err := Resolve(ctx, subscription.OrganizationID, kind, now)
	if err != nil {
		return err
	}

	// Contratación expresa: si existe prueba vigente, el período pago inicia al
	// vencer la prueba (sin superposición); si ya venció o no hay prueba, inicia
	// en la fecha efectiva de aceptación.
	billingStart := now
	if subscription.TrialEndsAt != nil && !now.After(*subscription.TrialEndsAt) && subscription.CommercialAcceptanceAt == nil {
		billingStart = *subscription.TrialEndsAt
	}
	months := AnnualMonths(subscription)
	contractEnd := AddMonthsAnchored(billingStart, months)
	protectedUntil := terms.ProtectsUntil(now)
	snapshot := terms.Snapshot()
	anchor := subscription.BillingAnchor
	if anchor == "" {
		anchor = models.AnchorContractAnniv
	}
	renewal := subscription.RenewalMode
	if renewal == "" {
		renewal = models.RenewalExpressOnly
	}

	if err := model.Update(ctx, subscription, db.Values{
		"status":                    models.SubscriptionActive,
		"commercial_acceptance_at":  now,
		"accepted_by":               *acceptance.ActorUserID,
		"accepted_price_per_member": price,
		"billing_starts_on":         billingStart,
		"billing_anchor":            anchor,
		"contract_started_on":       billingStart,
		"contract_ends_on":          contractEnd,
		"terms_snapshot":            snapshot,
		"protected_until":           protectedUntil,
		"renewal_mode":              renewal,
	}); err != nil {
		return err
	}
	subscription.Status = models.SubscriptionActive
	subscription.CommercialAcceptanceAt = &now
	subscription.BillingStartsOn = &billingStart
	subscription.ContractStartedOn = &billingStart
	subscription.ContractEndsOn = &contractEnd
	subscription.TermsSnapshot = &snapshot
	subscription.ProtectedUntil = &protectedUntil
	if err := recordLifecycleEvent(ctx, subscription, models.LifecycleAccepted, actor, "aceptación comercial", now, &billingStart, nil,
		map[string]any{"legal_acceptance_id": acceptance.ID}); err != nil {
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
	return db.Transaction(ctx, func(tx context.Context) error {
		sub, err := model.Query[models.Subscription]().WhereEq("id", subscription.ID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		now := date.Now(tx)
		if sub.Status != models.SubscriptionSuspended || sub.CommercialAcceptanceAt == nil ||
			sub.ContractEndsOn == nil || !now.Before(*sub.ContractEndsOn) ||
			(sub.CancellationEffectiveOn != nil && !now.Before(*sub.CancellationEffectiveOn)) {
			return ErrInvalidTransition
		}
		days, enforced, err := EffectiveInt(tx, models.RuleOverdueSuspendDays, now)
		if err != nil {
			return err
		}
		if enforced {
			periods, err := model.Query[models.BillingPeriod]().WhereEq("subscription_id", sub.ID).Get(tx)
			if err != nil {
				return err
			}
			for _, period := range periods {
				records, err := model.Query[models.BillingRecord]().WhereEq("billing_period_id", period.ID).
					WhereEq("status", models.BillingRecordIssued).With("payments").Get(tx)
				if err != nil {
					return err
				}
				for _, record := range records {
					var reconciled int64
					for _, payment := range record.Payments {
						if payment.Status == models.PaymentStatusReconciled {
							reconciled += payment.Amount
						}
					}
					if reconciled < record.Amount && !now.Before(billingRecordDueAt(period, record).Add(time.Duration(days)*24*time.Hour)) {
						return ErrInvalidTransition
					}
				}
			}
		}
		if err := model.Update(tx, &sub, db.Values{"status": models.SubscriptionActive}); err != nil {
			return err
		}
		if err := recordLifecycleEvent(tx, &sub, models.LifecycleReactivated, actor, "", now, nil, nil, nil); err != nil {
			return err
		}
		*subscription = sub
		return audit(tx, actor, "subscription.reactivated", sub.ID, ip)
	})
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
	terms, err := Resolve(ctx, organizationID, programKind, at)
	if err != nil {
		return 0, err
	}

	return terms.PricePerMember, nil
}

// SetBillingInterval cambia el intervalo de facturación de la suscripción.
func SetBillingInterval(ctx context.Context, subscription *models.Subscription, interval string, actor *models.User, ip string) error {
	if interval != models.BillingIntervalMonthly && interval != models.BillingIntervalAnnual {
		return ErrInvalidTransition
	}

	if err := model.Update(ctx, subscription, db.Values{"billing_interval": interval}); err != nil {
		return err
	}

	return audit(ctx, actor, "subscription.billing_interval_changed", subscription.ID, ip)
}

// RecordAnnualPayment registra el pago anticipado completo del período anual y
// habilita el descuento. Un pago parcial no llama a esta función.
func RecordAnnualPayment(ctx context.Context, subscription *models.Subscription, actor *models.User, ip string) error {
	if subscription.BillingInterval != models.BillingIntervalAnnual {
		return ErrInvalidTransition
	}

	now := date.Now(ctx)
	start := now
	if subscription.ContractStartedOn != nil {
		start = *subscription.ContractStartedOn
	}
	end := AddMonthsAnchored(start, AnnualContractMonths)
	if err := model.Update(ctx, subscription, db.Values{
		"annual_prepaid_at":   now,
		"contract_started_on": start,
		"contract_ends_on":    end,
	}); err != nil {
		return err
	}
	subscription.AnnualPrepaidAt = &now
	subscription.ContractStartedOn = &start
	subscription.ContractEndsOn = &end

	return audit(ctx, actor, "subscription.annual_prepaid", subscription.ID, ip)
}

// ExpireTrials suspende las suscripciones cuya prueba terminó sin aceptación.
func ExpireTrials(ctx context.Context, at time.Time) error {
	subscriptions, err := model.Query[models.Subscription]().
		WhereEq("status", models.SubscriptionTrialing).
		Get(ctx)
	if err != nil {
		return err
	}

	for i := range subscriptions {
		subscription := &subscriptions[i]
		if subscription.TrialEndsAt == nil || subscription.TrialEndsAt.After(at) {
			continue
		}
		if subscription.CommercialAcceptanceAt != nil {
			continue
		}

		if err := model.Update(ctx, subscription, db.Values{"status": models.SubscriptionSuspended}); err != nil {
			return err
		}
	}

	return nil
}

func audit(ctx context.Context, actor *models.User, action string, subscriptionID int64, ip string) error {
	if actor == nil {
		return nil
	}

	return tenancy.Write(ctx, &actor.ID, action, "subscription", subscriptionID, map[string]any{}, ip)
}
