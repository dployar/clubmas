package auth

import (
	"context"
	"errors"
	"strings"

	goauth "go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

type ForgotPassword struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword")
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := throttlePasswordReset(r, form.Email); err != nil {
		return web.Fail(err)
	}

	err = goauth.SendResetLinkWith(
		r,
		form.Email,
		func(ctx context.Context, user *models.User, link string) error {
			return mail.To(user).Queue(ctx, mails.ResetPassword{Name: user.Name, URL: link})
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Si ese correo tiene una cuenta, le enviamos un enlace para restablecer la contraseña.")

	return web.Back()
}

func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := throttlePasswordReset(r, form.Email); err != nil {
		return web.Fail(err)
	}

	if _, err := goauth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Tu contraseña fue restablecida.")

	return web.RedirectRoute("login")
}

func throttlePasswordReset(r *web.Request, email string) error {
	limit := rate.PerMinute(5)
	key := "password-reset:" + strings.ToLower(email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return tooMany.On("email", "Demasiados intentos. Probá de nuevo más tarde.")
		}

		return err
	}

	_ = rate.Hit(r, key, limit)

	return nil
}
