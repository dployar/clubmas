package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/app/perfil").AssertRedirect("/ingresar")
}

func TestUsersCanLogInWithValidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/ingresar", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/").
		AssertAuthenticatedAs(&user)
}

func TestUsersCannotLogInWithInvalidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/ingresar").Post("/ingresar", url.Values{
		"email":    {user.Email},
		"password": {"incorrecta"},
	}).AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/salir", nil).
		AssertRedirect("/").
		AssertGuest()
}
