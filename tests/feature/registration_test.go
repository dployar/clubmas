package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRegistrationRequiresAValidInvitation(t *testing.T) {
	client := tests.New(t)

	client.From("/registro/token-invalido").Post("/registro", url.Values{
		"token":                 {"token-invalido"},
		"name":                  {"Ana"},
		"email":                 {"ana@example.com"},
		"password":              {"secreto123"},
		"password_confirmation": {"secreto123"},
	}).AssertRedirectBackWithErrors("token").
		AssertGuest()
}

func TestUsersCanRegisterWithAnInvitation(t *testing.T) {
	client := tests.New(t)
	inviter := client.Create(factories.User)
	organization, program := createOrganizationBase(t, client)
	invitation := models.Invitation{
		OrganizationID:   organization.ID,
		BenefitProgramID: program.ID,
		Email:            "nueva@example.com",
		Token:            "token-valido",
		InvitedBy:        inviter.ID,
		ExpiresAt:        date.Now(client.Context()).Add(24 * time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	client.From("/registro/token-valido").Post("/registro", url.Values{
		"token":                 {"token-valido"},
		"name":                  {"Nueva Persona"},
		"email":                 {"nueva@example.com"},
		"password":              {"secreto123"},
		"password_confirmation": {"secreto123"},
	}).AssertRedirect("/verificar-correo").
		AssertAuthenticated()
}

func TestExpiredInvitationsCannotBeUsed(t *testing.T) {
	client := tests.New(t)
	inviter := client.Create(factories.User)
	organization, program := createOrganizationBase(t, client)
	invitation := models.Invitation{
		OrganizationID:   organization.ID,
		BenefitProgramID: program.ID,
		Email:            "tarde@example.com",
		Token:            "token-vencido",
		InvitedBy:        inviter.ID,
		ExpiresAt:        date.Now(client.Context()).Add(-time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	client.From("/registro/token-vencido").Post("/registro", url.Values{
		"token":                 {"token-vencido"},
		"name":                  {"Tarde"},
		"email":                 {"tarde@example.com"},
		"password":              {"secreto123"},
		"password_confirmation": {"secreto123"},
	}).AssertRedirectBackWithErrors("token").
		AssertGuest()
}
