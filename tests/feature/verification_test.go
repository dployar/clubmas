package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
)

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/reenviar-verificacion", nil).AssertRedirect("/")

	sent := emails.Queued[mails.VerifyEmail]()
	if len(sent) != 1 {
		t.Fatalf("se encolaron %d correos de verificación, se esperaba uno", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/")
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Post("/recuperar-contrasena", url.Values{"email": {user.Email}}).AssertRedirect("/")

	sent := emails.Queued[mails.ResetPassword]()
	if len(sent) != 1 {
		t.Fatalf("se encolaron %d correos de recuperación, se esperaba uno", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/restablecer-contrasena/")

	client.Post("/restablecer-contrasena", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"nueva-clave-123"},
		"password_confirmation": {"nueva-clave-123"},
	}).AssertRedirect("/ingresar")

	client.Post("/ingresar", url.Values{
		"email":    {user.Email},
		"password": {"nueva-clave-123"},
	}).AssertRedirect("/")
}
