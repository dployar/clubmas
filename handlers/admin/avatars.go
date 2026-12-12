package admin

import (
	"go.laravel.com/db"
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
		rule.Field(&f.Avatar, rule.Image, rule.Max(2048)),
	)
}

// OrganizationAvatarStore sube o reemplaza la imagen de cualquier organización.
func OrganizationAvatarStore(r *web.Request) *web.Response {
	organization, err := model.FromRoute[models.Organization](r, "organization")
	if err != nil {
		return web.Fail(err)
	}

	return storeAvatar(r, db.Table("organizations"), organization.ID, avatars.Target{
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

	return destroyAvatar(r, db.Table("organizations"), organization.ID, avatars.Target{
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

	return storeAvatar(r, db.Table("merchants"), merchant.ID, avatars.Target{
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

	return destroyAvatar(r, db.Table("merchants"), merchant.ID, avatars.Target{
		Kind: avatars.KindMerchant,
		ID:   merchant.ID,
		Name: merchant.Name,
	}, avatars.PublicIDOf(merchant.AvatarPublicID))
}

func storeAvatar(r *web.Request, table *db.Query, id int64, target avatars.Target, previous string) *web.Response {
	form, err := r.Validate[AdminAvatarForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = services.From(r).Avatars().Set(r, avatars.ActingFor(models.CurrentUser(r).ID, r.IP()), target, previous, avatars.FromUpload(form.Avatar), func(publicID string) error {
		_, err := table.WhereEq("id", id).Update(r, db.Values{"avatar_public_id": publicID})
		return err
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

func destroyAvatar(r *web.Request, table *db.Query, id int64, target avatars.Target, publicID string) *web.Response {
	err := services.From(r).Avatars().Clear(r, avatars.ActingFor(models.CurrentUser(r).ID, r.IP()), target, publicID, func(string) error {
		_, err := table.WhereEq("id", id).Update(r, db.Values{"avatar_public_id": nil})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Quitamos la imagen.")

	return web.Back()
}
