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

var (
	ErrCapacityExceeded = errors.New("la capacidad contratada está completa; requiere una ampliación expresa")
	ErrInvalidCapacity  = errors.New("operación de capacidad inválida")
)

type CapacitySummary struct {
	IncludedCapacity   int        `json:"included_capacity"`
	AdditionalCapacity int        `json:"additional_capacity"`
	TotalCapacity      int        `json:"total_capacity"`
	ActiveMembers      int        `json:"active_members"`
	AvailableSlots     int        `json:"available_slots"`
	ScheduledCapacity  *int       `json:"scheduled_additional_capacity,omitempty"`
	ScheduledEffective *time.Time `json:"scheduled_capacity_effective_on,omitempty"`
}

// ActiveMembersCount cuenta membresías actualmente activas del tenant.
func ActiveMembersCount(ctx context.Context, organizationID int64, at time.Time) (int, error) {
	memberships, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organizationID).
		WhereEq("status", models.MembershipActive).
		Get(ctx)
	if err != nil {
		return 0, err
	}
	count := 0
	for i := range memberships {
		m := &memberships[i]
		if m.ActivatedAt != nil && m.ActivatedAt.After(at) {
			continue
		}
		count++
	}
	return count, nil
}

// CapacitySummary calcula capacidad incluida (del plan), adicional contratada,
// total, habilitados y plazas disponibles. No crea 15 plazas individuales.
func SubscriptionCapacitySummary(ctx context.Context, subscription *models.Subscription, at time.Time) (CapacitySummary, error) {
	terms, err := ResolveForSubscription(ctx, subscription, "", at)
	if err != nil {
		return CapacitySummary{}, err
	}
	active, err := ActiveMembersCount(ctx, subscription.OrganizationID, at)
	if err != nil {
		return CapacitySummary{}, err
	}
	included := terms.IncludedMembers
	additional := subscription.AdditionalCapacity
	if additional < 0 {
		additional = 0
	}
	total := included + additional
	available := total - active
	if available < 0 {
		available = 0
	}
	return CapacitySummary{
		IncludedCapacity:   included,
		AdditionalCapacity: additional,
		TotalCapacity:      total,
		ActiveMembers:      active,
		AvailableSlots:     available,
		ScheduledCapacity:  subscription.ScheduledAdditionalCapacity,
		ScheduledEffective: subscription.ScheduledCapacityEffectiveOn,
	}, nil
}

// EnsureCapacityAvailableTx protege activaciones concurrentes dentro de una
// transacción existente con bloqueo de la suscripción.
func EnsureCapacityAvailableTx(tx context.Context, organizationID int64, at time.Time) error {
	sub, err := model.Query[models.Subscription]().WhereEq("organization_id", organizationID).LockForUpdate().First(tx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil
		}
		return err
	}
	// Si la suscripción no está contratada/en prueba, no se bloquea el alta
	// administrativa de prueba; el control aplica a subscription activa/trial.
	if sub.Status != models.SubscriptionActive && sub.Status != models.SubscriptionTrialing {
		return nil
	}
	summary, err := SubscriptionCapacitySummary(tx, &sub, at)
	if err != nil {
		return err
	}
	if summary.ActiveMembers >= summary.TotalCapacity {
		return ErrCapacityExceeded
	}
	return nil
}

// EnsureCapacityAvailable abre una transacción y verifica capacidad.
func EnsureCapacityAvailable(ctx context.Context, organizationID int64, at time.Time) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		return EnsureCapacityAvailableTx(tx, organizationID, at)
	})
}

// ExpandCapacity amplía capacidad adicional de forma transaccional e idempotente.
// En contrato anual emite el complemento por los meses restantes.
func ExpandCapacity(ctx context.Context, subscription *models.Subscription, delta int, actor *models.User, reason string, idempotencyKey *string, at time.Time, ip string) (*models.CapacityChange, *models.BillingRecord, error) {
	return expandCapacity(ctx, subscription, delta, actor, reason, idempotencyKey, at, ip, nil, nil)
}

func expandCapacity(ctx context.Context, subscription *models.Subscription, delta int, actor *models.User, reason string, idempotencyKey *string, at time.Time, ip string, validate func(context.Context, *models.Subscription) error, verifyRecord func(*models.BillingRecord) error) (*models.CapacityChange, *models.BillingRecord, error) {
	if subscription == nil || delta <= 0 {
		return nil, nil, ErrInvalidCapacity
	}
	var change *models.CapacityChange
	var record *models.BillingRecord
	err := db.Transaction(ctx, func(tx context.Context) error {
		sub, err := model.Query[models.Subscription]().WhereEq("id", subscription.ID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		if idempotencyKey != nil && *idempotencyKey != "" {
			if existing, err := model.Query[models.CapacityChange]().WhereEq("subscription_id", sub.ID).WhereEq("idempotency_key", *idempotencyKey).First(tx); err == nil {
				change = &existing
				if existing.BillingRecordID != nil {
					if rec, recErr := model.Query[models.BillingRecord]().Find(tx, *existing.BillingRecordID); recErr == nil {
						record = &rec
					}
				}
				return nil
			} else if !db.IsNotFound(err) {
				return err
			}
		}
		if validate != nil {
			if err := validate(tx, &sub); err != nil {
				return err
			}
		}
		after := sub.AdditionalCapacity + delta
		if err := model.Update(tx, &sub, db.Values{"additional_capacity": after}); err != nil {
			return err
		}
		reasonPtr := optionalString(reason)
		actorID := actorID(actor)
		change = &models.CapacityChange{
			SubscriptionID: sub.ID,
			OrganizationID: sub.OrganizationID,
			EventType:      models.CapacityEventExpansion,
			Delta:          delta,
			CapacityAfter:  after,
			EffectiveOn:    at,
			AuthorizedBy:   actorID,
			Reason:         reasonPtr,
			IdempotencyKey: idempotencyKey,
		}
		if err := model.Create(tx, change); err != nil {
			if db.IsUniqueViolation(err) && idempotencyKey != nil {
				if existing, findErr := model.Query[models.CapacityChange]().WhereEq("subscription_id", sub.ID).WhereEq("idempotency_key", *idempotencyKey).First(tx); findErr == nil {
					change = &existing
					return nil
				}
			}
			return err
		}
		if sub.BillingInterval == models.BillingIntervalAnnual && sub.AnnualPrepaidAt != nil {
			mode, ok, err := EffectiveText(tx, models.RuleAnnualAdditionalChargeMode, at)
			if err != nil {
				return err
			}
			if ok && mode == models.AnnualComplementRemaining {
				key := fmt.Sprintf("capacity-change:%d", change.ID)
				complement, err := CreateAnnualComplementRecord(tx, &sub, delta, at, key)
				if err != nil {
					return err
				}
				record = complement
				if err := model.Update(tx, change, db.Values{"billing_record_id": complement.ID}); err != nil {
					return err
				}
				change.BillingRecordID = &complement.ID
			}
		}
		if verifyRecord != nil {
			if err := verifyRecord(record); err != nil {
				return err
			}
		}
		if err := recordLifecycleEvent(tx, &sub, models.LifecycleCapacityExpanded, actor, reason, at, nil, idempotencyKey, nil); err != nil {
			return err
		}
		return audit(tx, actor, "billing.capacity.expanded", sub.ID, ip)
	})
	if err != nil {
		return nil, nil, err
	}
	return change, record, nil
}

// ScheduleCapacityReduction program a una reducción para el siguiente período.
func ScheduleCapacityReduction(ctx context.Context, subscription *models.Subscription, targetAdditional int, effectiveOn time.Time, actor *models.User, reason string, idempotencyKey *string, at time.Time, ip string) (*models.CapacityChange, error) {
	if subscription == nil || targetAdditional < 0 {
		return nil, ErrInvalidCapacity
	}
	var change *models.CapacityChange
	err := db.Transaction(ctx, func(tx context.Context) error {
		sub, err := model.Query[models.Subscription]().WhereEq("id", subscription.ID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		if targetAdditional >= sub.AdditionalCapacity {
			return ErrInvalidCapacity
		}
		if idempotencyKey != nil && *idempotencyKey != "" {
			if existing, err := model.Query[models.CapacityChange]().WhereEq("idempotency_key", *idempotencyKey).First(tx); err == nil {
				change = &existing
				return nil
			} else if !db.IsNotFound(err) {
				return err
			}
		}
		if err := model.Update(tx, &sub, db.Values{
			"scheduled_additional_capacity":   targetAdditional,
			"scheduled_capacity_effective_on": effectiveOn,
		}); err != nil {
			return err
		}
		delta := targetAdditional - sub.AdditionalCapacity
		change = &models.CapacityChange{
			SubscriptionID: sub.ID,
			OrganizationID: sub.OrganizationID,
			EventType:      models.CapacityEventReductionScheduled,
			Delta:          delta,
			CapacityAfter:  targetAdditional,
			EffectiveOn:    effectiveOn,
			AuthorizedBy:   actorID(actor),
			Reason:         optionalString(reason),
			IdempotencyKey: idempotencyKey,
		}
		if err := model.Create(tx, change); err != nil {
			return err
		}
		if err := recordLifecycleEvent(tx, &sub, models.LifecycleCapacityReductionScheduled, actor, reason, at, &effectiveOn, idempotencyKey, map[string]any{"target": targetAdditional}); err != nil {
			return err
		}
		return audit(tx, actor, "billing.capacity.reduction_scheduled", sub.ID, ip)
	})
	if err != nil {
		return nil, err
	}
	return change, nil
}

// ApplyScheduledCapacityChanges aplica reducciones cuya fecha efectiva venció.
func ApplyScheduledCapacityChanges(ctx context.Context, subscription *models.Subscription, at time.Time) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		sub, err := model.Query[models.Subscription]().WhereEq("id", subscription.ID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		if sub.ScheduledAdditionalCapacity == nil || sub.ScheduledCapacityEffectiveOn == nil || at.Before(*sub.ScheduledCapacityEffectiveOn) {
			return nil
		}
		target := *sub.ScheduledAdditionalCapacity
		delta := target - sub.AdditionalCapacity
		if err := model.Update(tx, &sub, db.Values{
			"additional_capacity":             target,
			"scheduled_additional_capacity":   nil,
			"scheduled_capacity_effective_on": nil,
		}); err != nil {
			return err
		}
		eventType := models.CapacityEventReductionApplied
		if delta > 0 {
			eventType = models.CapacityEventExpansion
		}
		change := models.CapacityChange{
			SubscriptionID: sub.ID,
			OrganizationID: sub.OrganizationID,
			EventType:      eventType,
			Delta:          delta,
			CapacityAfter:  target,
			EffectiveOn:    at,
			AppliedAt:      &at,
		}
		if err := model.Create(tx, &change); err != nil {
			return err
		}
		if delta <= 0 {
			if err := recordLifecycleEvent(tx, &sub, models.LifecycleCapacityReductionApplied, nil, "", at, nil, nil, map[string]any{"capacity_after": target}); err != nil {
				return err
			}
		}
		subscription.AdditionalCapacity = target
		subscription.ScheduledAdditionalCapacity = nil
		subscription.ScheduledCapacityEffectiveOn = nil
		return nil
	})
}

func optionalString(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func actorID(actor *models.User) *int64 {
	if actor == nil {
		return nil
	}
	id := actor.ID
	return &id
}
