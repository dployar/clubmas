package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestLogoutSendsUsersToLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	client.ActingAs(&user).Post("/logout", nil).AssertRedirect("/login")

	// La siguiente visita ya no tiene sesión y muestra el acceso.
	client.Get("/app").AssertRedirect("/login")
}

func TestLogoutInertiaVisitRendersLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithHeader("X-Inertia", "true").Post("/logout", nil).
		AssertInertia("Auth/Login").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Etc() })
}
