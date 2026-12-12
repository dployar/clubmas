package merchant

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/tenancy"
)

// Capabilities describe las acciones del portal que el rol del usuario puede
// usar. Es solo una ayuda de interfaz: los middlewares y las políticas siguen
// aplicando la autorización real en el servidor.
type Capabilities struct {
	CanRedeemCoupons  bool `json:"can_redeem_coupons"`
	CanManageBenefits bool `json:"can_manage_benefits"`
	CanManageProfile  bool `json:"can_manage_profile"`
}

// capabilities resuelve las acciones disponibles para el usuario en el comercio.
func capabilities(ctx context.Context, merchant *models.Merchant, user *models.User) (Capabilities, error) {
	if user == nil {
		return Capabilities{}, nil
	}
	if user.IsSuperadmin {
		return Capabilities{CanRedeemCoupons: true, CanManageBenefits: true, CanManageProfile: true}, nil
	}

	admin, err := tenancy.HasRoleInMerchant(ctx, user.ID, merchant.ID, "merchant_admin")
	if err != nil {
		return Capabilities{}, err
	}

	return Capabilities{
		// Cualquier miembro del comercio puede validar y canjear cupones.
		CanRedeemCoupons:  true,
		CanManageBenefits: admin,
		CanManageProfile:  admin,
	}, nil
}

// renderWithCapabilities agrega las capacidades del rol a los props de la
// pantalla del portal de comercio.
func renderWithCapabilities(r *web.Request, component string, merchant *models.Merchant, props inertia.Props) *web.Response {
	caps, err := capabilities(r.Context(), merchant, models.CurrentUser(r.Context()))
	if err != nil {
		return web.Fail(err)
	}

	props["capabilities"] = caps

	return inertia.Render(component, props)
}
