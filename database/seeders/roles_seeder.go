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
		role, err := firstOrCreate(
			func() (models.Role, error) {
				return model.Query[models.Role]().WhereEq("name", roles[i].Name).First(ctx)
			},
			func() (models.Role, error) {
				role := models.Role{Name: roles[i].Name, Label: roles[i].Label}
				if err := model.Create(ctx, &role); err != nil {
					return models.Role{}, err
				}
				return role, nil
			},
		)
		if err != nil {
			return err
		}
		createdRoles[role.Name] = &role
	}

	createdPerms := make(map[string]*models.Permission)
	for i := range permissions {
		permission, err := firstOrCreate(
			func() (models.Permission, error) {
				return model.Query[models.Permission]().WhereEq("name", permissions[i].Name).First(ctx)
			},
			func() (models.Permission, error) {
				permission := models.Permission{Name: permissions[i].Name}
				if err := model.Create(ctx, &permission); err != nil {
					return models.Permission{}, err
				}
				return permission, nil
			},
		)
		if err != nil {
			return err
		}
		createdPerms[permission.Name] = &permission
	}

	attach := func(roleName, permissionName string) error {
		roleID := createdRoles[roleName].ID
		permissionID := createdPerms[permissionName].ID
		exists, err := model.Query[models.RolePermission]().
			WhereEq("role_id", roleID).
			WhereEq("permission_id", permissionID).
			Exists(ctx)
		if err != nil || exists {
			return err
		}
		return model.Create(ctx, &models.RolePermission{RoleID: roleID, PermissionID: permissionID})
	}

	// Asignar todos los permisos al superadministrador
	for _, p := range createdPerms {
		if err := attach("superadmin", p.Name); err != nil {
			return err
		}
	}

	// Asignar permisos de negocio a org_admin
	for _, name := range []string{"benefits.publish", "benefits.suspend", "memberships.manage", "redemptions.validate"} {
		if err := attach("org_admin", name); err != nil {
			return err
		}
	}

	// Asignar permisos de comercio a merchant_admin y merchant_operator
	for _, roleName := range []string{"merchant_admin", "merchant_operator"} {
		if err := attach(roleName, "redemptions.validate"); err != nil {
			return err
		}
	}

	return nil
}
