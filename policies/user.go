package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// IsSuperadmin permite la acción solo al superadministrador de la plataforma.
func IsSuperadmin() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsSuperadmin)
	}
}

// HasRole permite la acción si el usuario tiene el rol dado en el contexto
// (organización o comercio) indicado.
func HasRole(roleName string) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.HasRole(roleName))
	}
}

// orAdmin envuelve una habilidad concediéndola también a los superadministradores.
func orAdmin(ability auth.Ability[models.User]) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsSuperadmin {
			return nil
		}
		return ability(ctx, user)
	}
}
