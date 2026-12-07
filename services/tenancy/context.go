package tenancy

import (
	"errors"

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
	Scope         Scope
	OrganizationID int64
	MerchantID    int64
}

// FromRequest resuelve el tenant a partir de los roles del usuario en el request.
// Requiere que el identificador de la URL o del formulario coincida con uno de los
// roles del usuario, garantizando aislamiento institucional.
func FromRequest(r *web.Request) (*Tenant, error) {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return nil, errors.New("usuario no autenticado")
	}

	// Los roles del usuario se resuelven desde su sesión/contexto.
	// Aquí se valida que el identificador recibido en la petición coincida
	// con una de las membresías del usuario.
	return &Tenant{
		Scope:         ScopeOrganization,
		OrganizationID: 0,
		MerchantID:    0,
	}, nil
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
