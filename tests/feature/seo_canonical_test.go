package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCanonicalUsesOfficialDomainRegardlessOfHost(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/", "/preguntas-frecuentes", "/precios"} {
		client.WithHeader("Host", "evil.example").
			WithHeader("X-Forwarded-Host", "evil.example").
			Get(path).
			AssertOK().
			AssertSee(`<link rel="canonical" href="https://nonify.app`).
			AssertDontSee("evil.example")
	}
}

func TestAuthenticationRoutesAreNoIndex(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/login", "/register", "/forgot-password"} {
		client.Get(path).AssertOK().AssertSee(`content="noindex, nofollow"`)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.EmailVerifiedAt = nil
	})
	client.ActingAs(&user).Get("/verify-email").AssertOK().AssertSee(`content="noindex, nofollow"`)
}
