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

var (
	// ErrOverlappingPlan indica que la nueva versión se solapa con otra vigente.
	ErrOverlappingPlan = errors.New("ya existe una versión de tarifa vigente para ese alcance")
)

// planScope identifica el alcance de una versión de tarifa.
type planScope struct {
	organization *int64
	kind         *string
}

// Resolve devuelve las condiciones vigentes más específicas para la
// organización y el tipo de programa. La precedencia es: organización y
// programa, organización, programa, global.
func Resolve(ctx context.Context, organizationID int64, programKind string, at time.Time) (Terms, error) {
	scopes := []planScope{{organization: &organizationID}}
	if programKind != "" {
		kind := programKind
		scopes = append([]planScope{{organization: &organizationID, kind: &kind}}, scopes...)
		scopes = append(scopes, planScope{kind: &kind})
	}
	scopes = append(scopes, planScope{})

	for _, scope := range scopes {
		plan, err := currentPlan(ctx, scope.organization, scope.kind, at, false)
		if err != nil {
			return Terms{}, err
		}
		if plan != nil {
			return TermsFromPlan(plan), nil
		}
	}

	return DefaultTerms(), nil
}

// ResolveOrganization devuelve las condiciones de la organización sin aplicar
// tarifas particulares por tipo de programa.
func ResolveOrganization(ctx context.Context, organizationID int64, at time.Time) (Terms, error) {
	return Resolve(ctx, organizationID, "", at)
}

// ResolveForSubscription prioriza las condiciones protegidas contratadas por la
// organización mientras la protección esté vigente.
func ResolveForSubscription(ctx context.Context, subscription *models.Subscription, programKind string, at time.Time) (Terms, error) {
	if subscription.ProtectedUntil != nil && at.Before(*subscription.ProtectedUntil) && subscription.TermsSnapshot != nil {
		if terms, err := TermsFromSnapshot(*subscription.TermsSnapshot); err == nil {
			return terms, nil
		}
	}

	return Resolve(ctx, subscription.OrganizationID, programKind, at)
}

// currentPlan busca la versión vigente de un alcance exacto.
func currentPlan(ctx context.Context, organizationID *int64, kind *string, at time.Time, lock bool) (*models.PricingPlan, error) {
	query := model.Query[models.PricingPlan]()
	if organizationID == nil {
		query = query.WhereNull("organization_id")
	} else {
		query = query.WhereEq("organization_id", *organizationID)
	}
	if kind == nil {
		query = query.WhereNull("benefit_program_kind")
	} else {
		query = query.WhereEq("benefit_program_kind", *kind)
	}
	if lock {
		query = query.LockForUpdate()
	}

	plans, err := query.OrderByDesc("starts_at").OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	for i := range plans {
		if plans[i].IsCurrent(at) {
			return &plans[i], nil
		}
	}

	return nil, nil
}

// CreatePlan registra una nueva versión de tarifa. Finaliza la versión anterior
// del mismo alcance y audita el cambio con el motivo indicado.
func CreatePlan(ctx context.Context, plan *models.PricingPlan, actor *models.User, reason, ip string) error {
	terms := TermsFromPlan(plan)
	if err := terms.Validate(); err != nil {
		return err
	}

	if plan.StartsAt == nil {
		now := date.Now(ctx)
		plan.StartsAt = &now
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		previous, err := currentPlan(ctx, plan.OrganizationID, plan.BenefitProgramKind, *plan.StartsAt, true)
		if err != nil {
			return err
		}

		if previous != nil {
			if previous.StartsAt != nil && !previous.StartsAt.Before(*plan.StartsAt) {
				return ErrOverlappingPlan
			}
			if err := model.Update(ctx, previous, db.Values{"ends_at": *plan.StartsAt}); err != nil {
				return err
			}
		}

		future, err := model.Query[models.PricingPlan]().
			WhereGt("starts_at", *plan.StartsAt).
			WhereNull("ends_at").
			Get(ctx)
		if err != nil {
			return err
		}
		for i := range future {
			if previous != nil && future[i].ID == previous.ID {
				continue
			}
			if future[i].Overlaps(plan) {
				return ErrOverlappingPlan
			}
		}

		if actor != nil {
			plan.CreatedBy = &actor.ID
		}
		if note := reason; note != "" && plan.Notes == nil {
			plan.Notes = &note
		}

		if err := model.Create(ctx, plan); err != nil {
			return err
		}

		if actor == nil {
			return nil
		}

		details := map[string]any{"motivo": reason}
		details["nueva"] = TermsFromPlan(plan).Snapshot()
		if previous != nil {
			details["anterior"] = TermsFromPlan(previous).Snapshot()
		}

		return tenancy.Write(ctx, &actor.ID, "pricing.version_created", "pricing_plan", plan.ID, details, ip)
	})
}

// EndPlan finaliza una versión vigente sin editar sus valores.
func EndPlan(ctx context.Context, plan *models.PricingPlan, actor *models.User, reason, ip string) error {
	if plan.EndsAt != nil {
		return ErrOverlappingPlan
	}

	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, plan, db.Values{"ends_at": now}); err != nil {
			return err
		}

		if actor == nil {
			return nil
		}

		return tenancy.Write(ctx, &actor.ID, "pricing.version_ended", "pricing_plan", plan.ID, map[string]any{
			"motivo":   reason,
			"finaliza": now,
			"tarifa":   TermsFromPlan(plan).Snapshot(),
		}, ip)
	})
}

// PlanHistoryQuery devuelve las versiones de tarifa de más reciente a más antigua.
func PlanHistoryQuery() *model.Builder[models.PricingPlan] {
	return model.Query[models.PricingPlan]().OrderByDesc("id")
}
