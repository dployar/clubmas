package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/services/tenancy"
)

// ManageOrganization permite administrar la configuración y los beneficiarios
// de una institución.
func ManageOrganization(organization *models.Organization) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		return organizationAbility(ctx, user, organization)
	}
}

// ManageMembership permite activar, suspender o desactivar una membresía.
func ManageMembership(membership *models.OrganizationMembership) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if membership == nil {
			return auth.Allow(user.IsSuperadmin)
		}

		if user.IsSuperadmin {
			return auth.Allow(true)
		}

		allowed, err := tenancy.HasRoleInOrganization(ctx, user.ID, membership.OrganizationID, "org_admin")
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

// ReviewEnrollment permite aprobar o rechazar una solicitud de afiliación.
func ReviewEnrollment(request *models.EnrollmentRequest) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if request == nil {
			return auth.Allow(user.IsSuperadmin)
		}

		if user.IsSuperadmin {
			return auth.Allow(true)
		}

		allowed, err := tenancy.HasRoleInOrganization(ctx, user.ID, request.OrganizationID, "org_admin")
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

func organizationAbility(ctx context.Context, user *models.User, organization *models.Organization) error {
	if user.IsSuperadmin {
		return auth.Allow(true)
	}
	if organization == nil {
		return auth.Allow(false)
	}

	allowed, err := tenancy.HasRoleInOrganization(ctx, user.ID, organization.ID, "org_admin")
	if err != nil {
		return err
	}

	return auth.Allow(allowed)
}
