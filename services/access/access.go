package access

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// IsInstitutionEnabled indica si la institución tiene la suscripción habilitada.
// Una institución sin suscripción registrada no habilita el acceso.
func IsInstitutionEnabled(ctx context.Context, organizationID int64, now time.Time) (bool, error) {
	subscription, err := model.Query[models.Subscription]().
		WhereEq("organization_id", organizationID).
		First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return subscription.IsEnabled(now), nil
}

// PickEnabled devuelve la primera membresía cuya institución está habilitada.
// Devuelve nil cuando ninguna lo está.
func PickEnabled(ctx context.Context, memberships []models.OrganizationMembership, now time.Time) (*models.OrganizationMembership, error) {
	for i := range memberships {
		enabled, err := IsInstitutionEnabled(ctx, memberships[i].OrganizationID, now)
		if err != nil {
			return nil, err
		}
		if enabled {
			return &memberships[i], nil
		}
	}

	return nil, nil
}

// EnabledMembership devuelve la primera membresía activa del usuario cuya
// institución tiene la suscripción habilitada.
func EnabledMembership(ctx context.Context, user *models.User) (*models.OrganizationMembership, error) {
	memberships, err := activeMemberships(ctx, user)
	if err != nil {
		return nil, err
	}

	return PickEnabled(ctx, memberships, date.Now(ctx))
}

// AnyEnabledMembership indica si al menos una membresía activa da acceso.
func AnyEnabledMembership(ctx context.Context, user *models.User) (bool, error) {
	membership, err := EnabledMembership(ctx, user)
	if err != nil {
		return false, err
	}

	return membership != nil, nil
}

func activeMemberships(ctx context.Context, user *models.User) ([]models.OrganizationMembership, error) {
	return model.Query[models.OrganizationMembership]().
		WhereEq("email", user.Email).
		WhereEq("status", models.MembershipActive).
		OrderBy("id").
		Get(ctx)
}
