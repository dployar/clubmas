package organization

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/services/avatars"
	"app/services/tenancy"
)

// OrganizationAvatarForm recibe la imagen institucional.
type OrganizationAvatarForm struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *OrganizationAvatarForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Avatar, rule.Mimes("image/jpeg", "image/png", "image/webp"), rule.Max(2048)),
	)
}

// AvatarStore sube o reemplaza la imagen de la organización actual.
func AvatarStore(r *web.Request) *web.Response {
	organization, response := organizationForAvatar(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[OrganizationAvatarForm]()
	if err != nil {
		return web.Fail(err)
	}

	target := avatars.Target{Kind: avatars.KindOrganization, ID: organization.ID, Name: organization.TradeName}

	previous := avatars.PublicIDOf(organization.AvatarPublicID)
	err = services.From(r).Avatars().Set(r, avatars.ActingFor(models.CurrentUser(r).ID, r.IP()), target, previous, avatars.FromUpload(form.Avatar), func(publicID string) error {
		return avatars.SaveConditional(r, "organizations", organization.ID, previous, publicID)
	})
	if err != nil {
		if avatars.IsInputError(err) {
			return web.Invalid("avatar", "No se pudo guardar la imagen. Intentá de nuevo.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "status", "La imagen de la organización se actualizó.")

	return web.Back()
}

// AvatarDestroy quita la imagen de la organización actual.
func AvatarDestroy(r *web.Request) *web.Response {
	organization, response := organizationForAvatar(r)
	if response != nil {
		return response
	}

	target := avatars.Target{Kind: avatars.KindOrganization, ID: organization.ID, Name: organization.TradeName}

	previous := avatars.PublicIDOf(organization.AvatarPublicID)
	err := services.From(r).Avatars().Clear(r, avatars.ActingFor(models.CurrentUser(r).ID, r.IP()), target, previous, func(value string) error {
		return avatars.SaveConditional(r, "organizations", organization.ID, previous, value)
	})
	if err != nil {
		if avatars.IsInputError(err) {
			return web.Invalid("avatar", "El avatar cambió. Intentá de nuevo.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Quitamos la imagen de la organización.")

	return web.Back()
}

// organizationForAvatar resuelve la organización y exige permiso de gestión.
func organizationForAvatar(r *web.Request) (*models.Organization, *web.Response) {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return nil, web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return nil, web.Fail(err)
	}

	return organization, nil
}
