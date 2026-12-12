package auth

import (
	"strings"
	"time"

	goauth "go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/services/avatars"
)

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
	Phone string `json:"phone"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	user := r.User[models.User]()

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]().Ignore(user)),
		rule.Field(&f.Phone, rule.Max(30)),
	), nil
}

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, goauth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func optionalValue(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return value
}

func ShowProfile(r *web.Request) *web.Response {
	user := r.User[models.User]()

	sessions, err := activeSessions(r, user.ID, r.Session().ID())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Beneficiary/Profile", inertia.Props{
		"user":     user,
		"sessions": sessions,
		"avatar":   services.From(r).Avatars().Build(avatars.Target{Kind: avatars.KindUser, ID: user.ID, Name: user.Name}, avatars.PublicIDOf(user.AvatarPublicID)),
	})
}

func UpdateProfileHandler(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()

	if form.Email != user.Email {
		if _, err := db.Table("users").WhereEq("id", user.ID).Update(r, db.Values{
			"name":              form.Name,
			"email":             form.Email,
			"phone":             optionalValue(form.Phone),
			"email_verified_at": nil,
		}); err != nil {
			return web.Fail(err)
		}

		if err := sendVerification(r, user); err != nil {
			return web.Fail(err)
		}

		inertia.Flash(r, "status", "Actualizamos tus datos. Verificá tu nuevo correo.")

		return web.RedirectRoute("verification.notice")
	}

	if _, err := db.Table("users").WhereEq("id", user.ID).Update(r, db.Values{
		"name":  form.Name,
		"phone": optionalValue(form.Phone),
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Tus datos se guardaron.")

	return web.Back()
}

func UpdatePasswordHandler(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := goauth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Tu contraseña se actualizó.")

	return web.Back()
}

type SessionInfo struct {
	ID           string    `json:"id"`
	IPAddress    *string   `json:"ip_address"`
	UserAgent    *string   `json:"user_agent"`
	LastActivity time.Time `json:"last_activity"`
	Current      bool      `json:"current"`
}
