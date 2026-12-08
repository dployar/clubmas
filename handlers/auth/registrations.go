package auth

import (
	"net/http"
	"strings"

	goauth "go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Register struct {
	Token    string `json:"token"`
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func ShowRegistration(r *web.Request) *web.Response {
	invitation, ok, err := findPendingInvitation(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Auth/Register", inertia.Props{
		"token": invitation.Token,
		"email": invitation.Email,
	})
}

func StoreRegistration(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	invitation, ok, err := findPendingInvitation(r, form.Token)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Invalid("token", "La invitación no es válida o venció.")
	}
	if !strings.EqualFold(invitation.Email, form.Email) {
		return web.Invalid("email", "El correo no coincide con la invitación.")
	}

	if _, err := model.Query[models.User]().Where("email", "=", form.Email).First(r); err == nil {
		return web.Invalid("email", "Ya existe una cuenta con ese correo.")
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, invitation, db.Values{"accepted_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	if err := goauth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if err := sendVerification(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("verification.notice")
}

func findPendingInvitation(r *web.Request, token string) (*models.Invitation, bool, error) {
	if token == "" {
		return nil, false, nil
	}

	invitation, err := model.Query[models.Invitation]().Where("token", "=", token).First(r)
	if db.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return &invitation, invitation.IsPending(date.Now(r)), nil
}
