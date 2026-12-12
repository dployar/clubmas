package tenancy

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// DashboardPath devuelve la pantalla inicial que corresponde al usuario según
// sus roles: administración de plataforma, organización, comercio o
// beneficiario. Si no tiene ningún rol se devuelve la portada pública.
func DashboardPath(ctx context.Context, user *models.User) (string, error) {
	if user.IsSuperadmin {
		return "/admin", nil
	}

	if _, err := CurrentOrganization(ctx, user); err == nil {
		return "/organization", nil
	} else if !db.IsNotFound(err) {
		return "", err
	}

	if _, err := CurrentMerchant(ctx, user); err == nil {
		return "/merchant", nil
	} else if !db.IsNotFound(err) {
		return "", err
	}

	memberships, err := model.Query[models.OrganizationMembership]().
		WhereEq("email", user.Email).
		WhereEq("status", models.MembershipActive).
		Count(ctx)
	if err != nil {
		return "", err
	}
	if memberships > 0 {
		return "/app", nil
	}

	return "/", nil
}
