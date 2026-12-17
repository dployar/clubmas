package admin

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/services/avatars"
)

// AdminAvatarForm recibe la imagen que gestiona el superadministrador.
type AdminAvatarForm struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *AdminAvatarForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Avatar, rule.Mimes("image/jpeg", "image/png", "image/webp"), rule.Max(2048)),
	)
}

// OrganizationAvatarStore sube o reemplaza la imagen de cualquier organización.
func OrganizationAvatarStore(r *web.Request) *web.Response {
	organization, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	return storeAvatar(r, "organizations", organization.ID, avatars.Target{
		Kind: avatars.KindOrganization,
		ID:   organization.ID,
		Name: organization.TradeName,
	}, avatars.PublicIDOf(organization.AvatarPublicID))
}

// OrganizationAvatarDestroy quita la imagen de cualquier organización.
func OrganizationAvatarDestroy(r *web.Request) *web.Response {
	organization, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	return destroyAvatar(r, "organizations", organization.ID, avatars.Target{
		Kind: avatars.KindOrganization,
		ID:   organization.ID,
		Name: organization.TradeName,
	}, avatars.PublicIDOf(organization.AvatarPublicID))
}

// MerchantAvatarStore sube o reemplaza la imagen de cualquier comercio.
func MerchantAvatarStore(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}

	return storeAvatar(r, "merchants", merchant.ID, avatars.Target{
		Kind: avatars.KindMerchant,
		ID:   merchant.ID,
		Name: merchant.Name,
	}, avatars.PublicIDOf(merchant.AvatarPublicID))
}

// MerchantAvatarDestroy quita la imagen de cualquier comercio.
func MerchantAvatarDestroy(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}

	return destroyAvatar(r, "merchants", merchant.ID, avatars.Target{
		Kind: avatars.KindMerchant,
		ID:   merchant.ID,
		Name: merchant.Name,
	}, avatars.PublicIDOf(merchant.AvatarPublicID))
}

func storeAvatar(r *web.Request, table string, id int64, target avatars.Target, previous string) *web.Response {
	form, err := r.Validate[AdminAvatarForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = services.From(r).Avatars().Set(r, avatars.ActingFor(models.CurrentUser(r).ID, r.IP()), target, previous, avatars.FromUpload(form.Avatar), func(publicID string) error {
		return avatars.SaveConditional(r, table, id, previous, publicID)
	})
	if err != nil {
		if avatars.IsInputError(err) {
			return web.Invalid("avatar", "No se pudo guardar la imagen. Intentá de nuevo.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "status", "La imagen se actualizó.")

	return web.Back()
}

func destroyAvatar(r *web.Request, table string, id int64, target avatars.Target, publicID string) *web.Response {
	err := services.From(r).Avatars().Clear(r, avatars.ActingFor(models.CurrentUser(r).ID, r.IP()), target, publicID, func(value string) error {
		return avatars.SaveConditional(r, table, id, publicID, value)
	})
	if err != nil {
		if avatars.IsInputError(err) {
			return web.Invalid("avatar", "El avatar cambió. Intentá de nuevo.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Quitamos la imagen.")

	return web.Back()
}
