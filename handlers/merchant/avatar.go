package merchant

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/services/avatars"
)

// MerchantAvatarForm recibe la imagen del comercio.
type MerchantAvatarForm struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *MerchantAvatarForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Avatar, rule.Image, rule.Max(2048)),
	)
}

// AvatarStore sube o reemplaza la imagen del comercio actual.
func AvatarStore(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[MerchantAvatarForm]()
	if err != nil {
		return web.Fail(err)
	}

	target := avatars.Target{Kind: avatars.KindMerchant, ID: merchant.ID, Name: merchant.Name}

	err = services.From(r).Avatars().Set(r, avatars.ActingFor(models.CurrentUser(r).ID, r.IP()), target, avatars.PublicIDOf(merchant.AvatarPublicID), avatars.FromUpload(form.Avatar), func(publicID string) error {
		_, err := db.Table("merchants").WhereEq("id", merchant.ID).Update(r, db.Values{"avatar_public_id": publicID})
		return err
	})
	if err != nil {
		if avatars.IsInputError(err) {
			return web.Invalid("avatar", "No se pudo guardar la imagen. Intentá de nuevo.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "status", "La imagen del comercio se actualizó.")

	return web.Back()
}

// AvatarDestroy quita la imagen del comercio actual.
func AvatarDestroy(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	target := avatars.Target{Kind: avatars.KindMerchant, ID: merchant.ID, Name: merchant.Name}

	err := services.From(r).Avatars().Clear(r, avatars.ActingFor(models.CurrentUser(r).ID, r.IP()), target, avatars.PublicIDOf(merchant.AvatarPublicID), func(string) error {
		_, err := db.Table("merchants").WhereEq("id", merchant.ID).Update(r, db.Values{"avatar_public_id": nil})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Quitamos la imagen del comercio.")

	return web.Back()
}
