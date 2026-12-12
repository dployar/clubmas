package auth

import (
	"errors"
	"strings"

	goauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/tenancy"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Demasiados intentos de acceso. Probá de nuevo más tarde."))
		}

		return web.Fail(err)
	}

	if err := goauth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)

		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	user := models.CurrentUser(r.Context())
	if user == nil {
		return goauth.RedirectIntendedRoute("home")
	}

	path, err := tenancy.DashboardPath(r.Context(), user)
	if err != nil {
		return web.Fail(err)
	}

	return goauth.RedirectIntended(path)
}

func Destroy(r *web.Request) *web.Response {
	if err := goauth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	if r.Header.Get("X-Inertia") != "" {
		// En una visita Inertia, devolver la pantalla de acceso sin recargar la landing.
		return inertia.Render("Auth/Login")
	}

	return web.RedirectRoute("login")
}
