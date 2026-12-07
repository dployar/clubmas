package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func Roles(ctx context.Context) error {
	roles := []models.Role{
		{Name: "superadmin", Label: "Superadministrador"},
		{Name: "org_admin", Label: "Administrador empresarial"},
		{Name: "merchant_admin", Label: "Administrador de comercio"},
		{Name: "merchant_operator", Label: "Operador de comercio"},
		{Name: "beneficiary", Label: "Beneficiario"},
	}

	permissions := []models.Permission{
		{Name: "benefits.publish"},
		{Name: "benefits.suspend"},
		{Name: "billing.manage"},
		{Name: "memberships.manage"},
		{Name: "merchants.manage"},
		{Name: "redemptions.validate"},
		{Name: "organizations.manage"},
	}

	createdRoles := make(map[string]*models.Role)
	for i := range roles {
		if err := model.Create(ctx, &roles[i]); err != nil {
			return err
		}
		createdRoles[roles[i].Name] = &roles[i]
	}

	createdPerms := make(map[string]*models.Permission)
	for i := range permissions {
		if err := model.Create(ctx, &permissions[i]); err != nil {
			return err
		}
		createdPerms[permissions[i].Name] = &permissions[i]
	}

	// Asignar todos los permisos al superadministrador
	for _, p := range createdPerms {
		if err := model.Create(ctx, &models.RolePermission{
			RoleID:       createdRoles["superadmin"].ID,
			PermissionID: p.ID,
		}); err != nil {
			return err
		}
	}

	// Asignar permisos de negocio a org_admin
	for _, name := range []string{"benefits.publish", "benefits.suspend", "memberships.manage", "redemptions.validate"} {
		if err := model.Create(ctx, &models.RolePermission{
			RoleID:       createdRoles["org_admin"].ID,
			PermissionID: createdPerms[name].ID,
		}); err != nil {
			return err
		}
	}

	// Asignar permisos de comercio a merchant_admin y merchant_operator
	for _, roleName := range []string{"merchant_admin", "merchant_operator"} {
		if err := model.Create(ctx, &models.RolePermission{
			RoleID:       createdRoles[roleName].ID,
			PermissionID: createdPerms["redemptions.validate"].ID,
		}); err != nil {
			return err
		}
	}

	return nil
}
