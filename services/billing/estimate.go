package billing

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// EstimateMonthly calcula el importe mensual estimado de la organización con su
// padrón activo actual y las condiciones vigentes. No cierra períodos ni
// escribe snapshots: sirve para informes y reportes agregados.
func EstimateMonthly(ctx context.Context, organizationID int64, at time.Time) (Amount, error) {
	counts, err := activePrograms(ctx, organizationID, at)
	if err != nil {
		return Amount{}, err
	}

	terms := DefaultTerms()
	subscription, err := model.Query[models.Subscription]().WhereEq("organization_id", organizationID).First(ctx)
	if err == nil {
		terms, err = ResolveForSubscription(ctx, &subscription, "", at)
		if err != nil {
			return Amount{}, err
		}
	} else if !db.IsNotFound(err) {
		return Amount{}, err
	}

	programs := make([]ProgramCount, 0, len(counts))
	for i := range counts {
		price := terms.PricePerMember
		resolved, err := Resolve(ctx, organizationID, counts[i].Kind, at)
		if err != nil {
			return Amount{}, err
		}
		if resolved.PricePerMember > 0 {
			price = resolved.PricePerMember
		}
		counts[i].PricePerMember = price
		programs = append(programs, counts[i])
	}

	return Calculate(terms, programs, false), nil
}

// activePrograms agrupa las membresías activas de la organización por programa.
func activePrograms(ctx context.Context, organizationID int64, at time.Time) ([]ProgramCount, error) {
	memberships, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organizationID).
		WhereEq("status", models.MembershipActive).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	type programKey struct {
		id   int64
		kind string
	}

	counts := map[programKey]int{}
	for i := range memberships {
		membership := &memberships[i]
		if membership.ActivatedAt != nil && membership.ActivatedAt.After(at) {
			continue
		}

		program, err := model.Query[models.BenefitProgram]().Find(ctx, membership.BenefitProgramID)
		if err != nil {
			if db.IsNotFound(err) {
				continue
			}
			return nil, err
		}

		counts[programKey{id: program.ID, kind: program.Kind}]++
	}

	programs := make([]ProgramCount, 0, len(counts))
	for key, members := range counts {
		programs = append(programs, ProgramCount{ProgramID: key.id, Kind: key.kind, Members: members})
	}
	sort.Slice(programs, func(i, j int) bool {
		if programs[i].Kind != programs[j].Kind {
			return programs[i].Kind < programs[j].Kind
		}
		return programs[i].ProgramID < programs[j].ProgramID
	})

	return programs, nil
}
