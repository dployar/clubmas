package auth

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

// AvatarForm recibe la imagen del avatar propio.
type AvatarForm struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *AvatarForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Avatar, rule.Image, rule.Max(2048)),
	)
}

// AvatarStore sube o reemplaza el avatar del usuario autenticado.
func AvatarStore(r *web.Request) *web.Response {
	form, err := r.Validate[AvatarForm]()
	if err != nil {
		return web.Fail(err)
	}

	current, err := model.Query[models.User]().WhereEq("id", r.User[models.User]().ID).First(r)
	if err != nil {
		return web.Fail(err)
	}

	target := avatars.Target{Kind: avatars.KindUser, ID: current.ID, Name: current.Name}

	err = services.From(r).Avatars().Set(r, avatars.ActingFor(current.ID, r.IP()), target, avatars.PublicIDOf(current.AvatarPublicID), avatars.FromUpload(form.Avatar), func(publicID string) error {
		_, err := db.Table("users").WhereEq("id", current.ID).Update(r, db.Values{"avatar_public_id": publicID})
		return err
	})
	if err != nil {
		if avatars.IsInputError(err) {
			return web.Invalid("avatar", "No se pudo guardar la imagen. Intentá de nuevo.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Tu foto de perfil se actualizó.")

	return web.Back()
}

// AvatarDestroy quita el avatar del usuario autenticado.
func AvatarDestroy(r *web.Request) *web.Response {
	current, err := model.Query[models.User]().WhereEq("id", r.User[models.User]().ID).First(r)
	if err != nil {
		return web.Fail(err)
	}

	target := avatars.Target{Kind: avatars.KindUser, ID: current.ID, Name: current.Name}

	err = services.From(r).Avatars().Clear(r, avatars.ActingFor(current.ID, r.IP()), target, avatars.PublicIDOf(current.AvatarPublicID), func(string) error {
		_, err := db.Table("users").WhereEq("id", current.ID).Update(r, db.Values{"avatar_public_id": nil})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Quitamos tu foto de perfil.")

	return web.Back()
}
