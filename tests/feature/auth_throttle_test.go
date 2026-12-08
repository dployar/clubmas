package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestLoginIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	form := url.Values{
		"email":    {user.Email},
		"password": {"incorrecta"},
	}

	for range 5 {
		client.Post("/ingresar", form).AssertInvalid("email")
	}

	client.Post("/ingresar", form).
		AssertInvalidMessage("email", "Demasiados intentos")
}
