package tenancy

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Scope identifica el contexto de aislamiento de una operación.
type Scope string

const (
	// ScopeOrganization indica que la operación pertenece a una organización.
	ScopeOrganization Scope = "organization"
	// ScopeMerchant indica que la operación pertenece a un comercio.
	ScopeMerchant Scope = "merchant"
)

// Tenant guarda el contexto de institución/comercio resuelto para el usuario actual.
type Tenant struct {
	Scope          Scope
	OrganizationID int64
	MerchantID     int64
}

// FromRequest resuelve el tenant a partir de los roles del usuario en el request.
func FromRequest(r *web.Request) (*Tenant, error) {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return nil, errors.New("usuario no autenticado")
	}

	organization, err := CurrentOrganization(r, user)
	if err != nil {
		return nil, err
	}

	return &Tenant{Scope: ScopeOrganization, OrganizationID: organization.ID}, nil
}

// RequireOrganization exige que el tenant corresponda a una organización.
func RequireOrganization(t *Tenant) error {
	if t.Scope != ScopeOrganization {
		return errors.New("operación no permitida en este contexto")
	}
	return nil
}

// RequireMerchant exige que el tenant corresponda a un comercio.
func RequireMerchant(t *Tenant) error {
	if t.Scope != ScopeMerchant {
		return errors.New("operación no permitida en este contexto")
	}
	return nil
}

// CurrentOrganization devuelve la organización sobre la que opera el usuario.
// Se resuelve desde sus roles con contexto institucional, nunca desde un
// identificador enviado por el cliente.
func CurrentOrganization(ctx context.Context, user *models.User) (*models.Organization, error) {
	userRoles, err := model.Query[models.UserRole]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for _, userRole := range userRoles {
		if userRole.OrganizationID == nil {
			continue
		}

		organization, err := model.Query[models.Organization]().Find(ctx, *userRole.OrganizationID)
		if err != nil {
			return nil, err
		}

		return &organization, nil
	}

	return nil, &db.NotFoundError{Table: "organizations"}
}

// HasRoleInOrganization indica si el usuario tiene alguno de los roles dados
// dentro de una organización concreta.
func HasRoleInOrganization(ctx context.Context, userID, organizationID int64, roles ...string) (bool, error) {
	userRoles, err := model.Query[models.UserRole]().
		WhereEq("user_id", userID).
		WhereEq("organization_id", organizationID).
		Get(ctx)
	if err != nil {
		return false, err
	}

	for _, userRole := range userRoles {
		role, err := model.Query[models.Role]().Find(ctx, userRole.RoleID)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return false, err
		}

		for _, name := range roles {
			if role.Name == name {
				return true, nil
			}
		}
	}

	return false, nil
}

// CurrentMerchant devuelve el comercio sobre el que opera el usuario.
func CurrentMerchant(ctx context.Context, user *models.User) (*models.Merchant, error) {
	userRoles, err := model.Query[models.UserRole]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for _, userRole := range userRoles {
		if userRole.MerchantID == nil {
			continue
		}

		merchant, err := model.Query[models.Merchant]().Find(ctx, *userRole.MerchantID)
		if err != nil {
			return nil, err
		}

		return &merchant, nil
	}

	return nil, &db.NotFoundError{Table: "merchants"}
}

// HasRoleInMerchant indica si el usuario tiene alguno de los roles dados en el comercio.
func HasRoleInMerchant(ctx context.Context, userID, merchantID int64, roles ...string) (bool, error) {
	userRoles, err := model.Query[models.UserRole]().
		WhereEq("user_id", userID).
		WhereEq("merchant_id", merchantID).
		Get(ctx)
	if err != nil {
		return false, err
	}

	for _, userRole := range userRoles {
		role, err := model.Query[models.Role]().Find(ctx, userRole.RoleID)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return false, err
		}

		for _, name := range roles {
			if role.Name == name {
				return true, nil
			}
		}
	}

	return false, nil
}
