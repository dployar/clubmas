package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const LifecycleCancellationWithdrawn = "cancellation_withdrawn"

var ErrCancellationNotActive = errors.New("no existe una cancelación programada activa")

func recordLifecycleEvent(ctx context.Context, subscription *models.Subscription, eventType string, actor *models.User, reason string, at time.Time, effectiveOn *time.Time, idempotencyKey *string, metadata map[string]any) error {
	if idempotencyKey != nil && *idempotencyKey != "" {
		if existing, err := model.Query[models.SubscriptionLifecycleEvent]().WhereEq("idempotency_key", *idempotencyKey).First(ctx); err == nil {
			_ = existing
			return nil
		} else if err != nil && !db.IsNotFound(err) {
			return err
		}
	}
	var meta *models.JSON
	if len(metadata) > 0 {
		value := models.JSON(metadata)
		meta = &value
	}
	event := models.SubscriptionLifecycleEvent{
		SubscriptionID: subscription.ID,
		OrganizationID: subscription.OrganizationID,
		EventType:      eventType,
		OccurredAt:     at,
		EffectiveOn:    effectiveOn,
		ActorUserID:    actorID(actor),
		Reason:         optionalString(reason),
		Metadata:       meta,
		IdempotencyKey: idempotencyKey,
	}
	if err := model.Create(ctx, &event); err != nil {
		if db.IsUniqueViolation(err) {
			return nil
		}
		return err
	}
	return nil
}

// RequestCancellation registra una cancelación programada al final del período
// contratado. No revoca el acceso durante el período pagado.
func RequestCancellation(ctx context.Context, subscription *models.Subscription, actor *models.User, reason string, idempotencyKey *string, at time.Time, ip string) (*models.Subscription, error) {
	err := db.Transaction(ctx, func(tx context.Context) error {
		sub, err := model.Query[models.Subscription]().WhereEq("id", subscription.ID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		if sub.Status == models.SubscriptionCancelled {
			return ErrInvalidTransition
		}
		if idempotencyKey != nil && *idempotencyKey != "" {
			if _, err := model.Query[models.SubscriptionLifecycleEvent]().WhereEq("idempotency_key", *idempotencyKey).First(tx); err == nil {
				*subscription = sub
				return nil
			} else if !db.IsNotFound(err) {
				return err
			}
		}
		effective := sub.ContractEndsOn
		if effective == nil {
			_, _, next := SubscriptionPeriodWindow(&sub, at)
			effective = &next
		}
		if err := model.Update(tx, &sub, db.Values{
			"cancellation_requested_at": at,
			"cancellation_effective_on": effective,
		}); err != nil {
			return err
		}
		if err := recordLifecycleEvent(tx, &sub, models.LifecycleCancelRequested, actor, reason, at, effective, idempotencyKey, nil); err != nil {
			return err
		}
		scheduledKey := ""
		if idempotencyKey != nil {
			scheduledKey = *idempotencyKey + ":scheduled"
		}
		var sk *string
		if scheduledKey != "" {
			sk = &scheduledKey
		}
		if err := recordLifecycleEvent(tx, &sub, models.LifecycleCancellationScheduled, actor, reason, at, effective, sk, nil); err != nil {
			return err
		}
		*subscription = sub
		return audit(tx, actor, "subscription.cancel_requested", sub.ID, ip)
	})
	if err != nil {
		return nil, err
	}
	return subscription, nil
}

// WithdrawCancellation retira una cancelación programada antes de su fecha efectiva.
func WithdrawCancellation(ctx context.Context, subscription *models.Subscription, actor *models.User, reason string, idempotencyKey *string, at time.Time, ip string) (*models.Subscription, error) {
	err := db.Transaction(ctx, func(tx context.Context) error {
		sub, err := model.Query[models.Subscription]().WhereEq("id", subscription.ID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		if sub.CancellationEffectiveOn == nil || sub.CancellationRequestedAt == nil || sub.Status == models.SubscriptionCancelled {
			return ErrCancellationNotActive
		}
		if !at.Before(*sub.CancellationEffectiveOn) {
			return ErrCancellationNotActive
		}
		if idempotencyKey != nil && *idempotencyKey != "" {
			if _, err := model.Query[models.SubscriptionLifecycleEvent]().WhereEq("idempotency_key", *idempotencyKey).First(tx); err == nil {
				*subscription = sub
				return nil
			} else if !db.IsNotFound(err) {
				return err
			}
		}
		if err := model.Update(tx, &sub, db.Values{
			"cancellation_requested_at": nil,
			"cancellation_effective_on": nil,
		}); err != nil {
			return err
		}
		if err := recordLifecycleEvent(tx, &sub, LifecycleCancellationWithdrawn, actor, reason, at, nil, idempotencyKey, nil); err != nil {
			return err
		}
		*subscription = sub
		return audit(tx, actor, "subscription.cancel_withdrawn", sub.ID, ip)
	})
	if err != nil {
		return nil, err
	}
	return subscription, nil
}

// ApplyDueLifecycleEvents materializa cancelaciones vencidas y vencimientos de prueba.
func ApplyDueLifecycleEvents(ctx context.Context, at time.Time) error {
	subscriptions, err := model.Query[models.Subscription]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range subscriptions {
		sub := &subscriptions[i]
		if err := db.Transaction(ctx, func(tx context.Context) error {
			locked, err := model.Query[models.Subscription]().WhereEq("id", sub.ID).LockForUpdate().First(tx)
			if err != nil {
				return err
			}
			if locked.Status == models.SubscriptionActive && locked.CancellationEffectiveOn != nil && !at.Before(*locked.CancellationEffectiveOn) {
				if err := model.Update(tx, &locked, db.Values{"status": models.SubscriptionCancelled}); err != nil {
					return err
				}
				key := fmt.Sprintf("cancelled:%d:%d", locked.ID, locked.CancellationEffectiveOn.Unix())
				if err := recordLifecycleEvent(tx, &locked, models.LifecycleCancelled, nil, "cancelación programada cumplida", at, locked.CancellationEffectiveOn, &key, nil); err != nil {
					return err
				}
			} else if locked.Status == models.SubscriptionActive && locked.ContractEndsOn != nil && !at.Before(*locked.ContractEndsOn) {
				// Sin renovación expresa, el contrato finaliza sin cargos futuros.
				if err := model.Update(tx, &locked, db.Values{"status": models.SubscriptionCancelled}); err != nil {
					return err
				}
				key := fmt.Sprintf("contract-ended:%d:%d", locked.ID, locked.ContractEndsOn.Unix())
				if err := recordLifecycleEvent(tx, &locked, models.LifecycleCancelled, nil, "fin de contrato sin renovación expresa", at, locked.ContractEndsOn, &key, nil); err != nil {
					return err
				}
			}
			if locked.Status == models.SubscriptionTrialing && locked.TrialEndsAt != nil && !locked.TrialEndsAt.After(at) && locked.CommercialAcceptanceAt == nil {
				if err := model.Update(tx, &locked, db.Values{"status": models.SubscriptionSuspended}); err != nil {
					return err
				}
				key := fmt.Sprintf("trial-expired:%d", locked.ID)
				if err := recordLifecycleEvent(tx, &locked, models.LifecycleTrialExpired, nil, "prueba de 30 días vencida", at, locked.TrialEndsAt, &key, nil); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}
		if err := ApplyScheduledCapacityChanges(ctx, sub, at); err != nil {
			return err
		}
	}
	return nil
}

// RenewSubscription registra una renovación exclusivamente expresa. No existe
// renovación automática silenciosa.
func RenewSubscription(ctx context.Context, subscription *models.Subscription, newEnd time.Time, actor *models.User, reason string, idempotencyKey *string, at time.Time, ip string) (*models.Subscription, error) {
	if subscription == nil || actor == nil {
		return nil, ErrInvalidTransition
	}
	err := db.Transaction(ctx, func(tx context.Context) error {
		sub, err := model.Query[models.Subscription]().WhereEq("id", subscription.ID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		if idempotencyKey != nil && *idempotencyKey != "" {
			if _, err := model.Query[models.SubscriptionLifecycleEvent]().WhereEq("subscription_id", sub.ID).WhereEq("event_type", models.LifecycleRenewed).WhereEq("idempotency_key", *idempotencyKey).First(tx); err == nil {
				*subscription = sub
				return nil
			} else if !db.IsNotFound(err) {
				return err
			}
		}
		if sub.ContractEndsOn == nil || sub.CommercialAcceptanceAt == nil {
			return ErrInvalidTransition
		}
		newStart := *sub.ContractEndsOn
		if !newEnd.Equal(AddMonthsAnchored(newStart, AnnualMonths(&sub))) {
			return ErrInvalidTransition
		}
		acceptance, err := requireSubscriptionAcceptance(tx, &sub, sub.CommercialAcceptanceAt, at)
		if err != nil {
			return err
		}
		if err := model.Update(tx, &sub, db.Values{
			"status":                    models.SubscriptionActive,
			"commercial_acceptance_at":  at,
			"accepted_by":               *acceptance.ActorUserID,
			"contract_started_on":       newStart,
			"contract_ends_on":          newEnd,
			"cancellation_requested_at": nil,
			"cancellation_effective_on": nil,
			"renewal_mode":              models.RenewalExpressRenewal,
		}); err != nil {
			return err
		}
		if err := recordLifecycleEvent(tx, &sub, models.LifecycleRenewed, actor, reason, at, &newStart, idempotencyKey, map[string]any{"contract_ends_on": newEnd, "legal_acceptance_id": acceptance.ID}); err != nil {
			return err
		}
		*subscription = sub
		return audit(tx, actor, "subscription.renewed", sub.ID, ip)
	})
	if err != nil {
		return nil, err
	}
	return subscription, nil
}

// EvaluateOverdue aplica avisos y suspensión solo si las reglas están aprobadas.
// No aplica intereses ni cargos.
func EvaluateOverdue(ctx context.Context, at time.Time) error {
	noticeDays, noticeOK, err := EffectiveInt(ctx, models.RuleOverdueNoticeDays, at)
	if err != nil {
		return err
	}
	suspendDays, suspendOK, err := EffectiveInt(ctx, models.RuleOverdueSuspendDays, at)
	if err != nil {
		return err
	}
	if !noticeOK && !suspendOK {
		return nil
	}
	subscriptions, err := model.Query[models.Subscription]().WhereEq("status", models.SubscriptionActive).Get(ctx)
	if err != nil {
		return err
	}
	for i := range subscriptions {
		sub := &subscriptions[i]
		periods, err := model.Query[models.BillingPeriod]().WhereEq("subscription_id", sub.ID).Get(ctx)
		if err != nil {
			return err
		}
		periodIDs := make([]int64, 0, len(periods))
		for _, period := range periods {
			if period.Status == models.BillingPeriodClosed {
				periodIDs = append(periodIDs, period.ID)
			}
		}
		if len(periodIDs) == 0 {
			continue
		}
		records, err := model.Query[models.BillingRecord]().WhereIn("billing_period_id", periodIDs).With("payments").Get(ctx)
		if err != nil {
			return err
		}
		for j := range records {
			rec := &records[j]
			if rec.Status != models.BillingRecordIssued || rec.FiscalDocumentStatus == "" {
				continue
			}
			if rec.PaymentStatus() == models.BillingStatusPaid {
				continue
			}
			var period models.BillingPeriod
			for _, candidate := range periods {
				if candidate.ID == rec.BillingPeriodID {
					period = candidate
					break
				}
			}
			due := billingRecordDueAt(period, *rec)
			if at.Before(due) {
				continue
			}
			days := int64(at.Sub(due).Hours() / 24)
			overdueKey := fmt.Sprintf("overdue:%d", rec.ID)
			if noticeOK && days >= noticeDays {
				_ = recordLifecycleEvent(ctx, sub, models.LifecycleOverdue, nil, "aviso de mora", at, nil, &overdueKey, map[string]any{"record_id": rec.ID, "days": days})
			}
			if suspendOK && days >= suspendDays && sub.Status == models.SubscriptionActive {
				suspendKey := fmt.Sprintf("overdue-suspended:%d", rec.ID)
				if err := db.Transaction(ctx, func(tx context.Context) error {
					locked, err := model.Query[models.Subscription]().WhereEq("id", sub.ID).LockForUpdate().First(tx)
					if err != nil {
						return err
					}
					if locked.Status != models.SubscriptionActive {
						return nil
					}
					if err := model.Update(tx, &locked, db.Values{"status": models.SubscriptionSuspended}); err != nil {
						return err
					}
					return recordLifecycleEvent(tx, &locked, models.LifecycleSuspended, nil, "suspensión por mora", at, nil, &suspendKey, map[string]any{"record_id": rec.ID})
				}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func billingRecordDueAt(period models.BillingPeriod, record models.BillingRecord) time.Time {
	if record.DueOn != nil {
		return *record.DueOn
	}
	return endOfDay(period.EndsOn).AddDate(0, 0, 1)
}
