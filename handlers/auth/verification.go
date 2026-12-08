package auth

import (
	"context"
	"errors"

	goauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

func sendVerification(r *web.Request, user *models.User) error {
	return goauth.SendVerificationLinkWith(
		r,
		user,
		func(ctx context.Context, user *models.User, link string) error {
			return mail.To(user).Queue(ctx, mails.VerifyEmail{Name: user.Name, URL: link})
		},
	)
}

func Notice(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.EmailVerifiedAt != nil {
		return goauth.RedirectIntended("/")
	}

	return inertia.Render("Auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Resend(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.EmailVerifiedAt != nil {
		return goauth.RedirectIntended("/")
	}

	if err := sendVerification(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Te enviamos un nuevo enlace de verificación.")

	return web.Back()
}

func Verify(r *web.Request) *web.Response {
	_, err := goauth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, goauth.ErrInvalidVerificationLink):
		inertia.Flash(r, "status", "El enlace de verificación venció o no es válido. Pedí uno nuevo.")

		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Tu correo está verificado.")

	return goauth.RedirectIntended("/")
}
