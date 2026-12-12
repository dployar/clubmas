package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// pilotOrganization crea una empresa activa con un programa de empleados.
func pilotOrganization(t *testing.T, client *laraveltest.Client) (models.Organization, models.BenefitProgram) {
	t.Helper()

	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa " + str.Random(6),
		LegalName:       "Empresa Piloto SA",
		TaxID:           "800-" + str.Random(6),
		ContactName:     "Administrador",
		Email:           str.Random(10) + "@example.com",
		Phone:           "0981000000",
		Status:          models.OrganizationActive,
		EnrollmentToken: str.Random(32),
	}
	if err := model.Create(client.Context(), &organization); err != nil {
		t.Fatal(err)
	}

	program := models.BenefitProgram{
		OrganizationID: organization.ID,
		Kind:           models.ProgramEmployees,
		Name:           "Empleados",
	}
	if err := model.Create(client.Context(), &program); err != nil {
		t.Fatal(err)
	}

	return organization, program
}

// pilotSubscription crea la suscripción de una empresa.
func pilotSubscription(t *testing.T, client *laraveltest.Client, organizationID int64) models.Subscription {
	t.Helper()

	subscription := models.Subscription{
		OrganizationID: organizationID,
		Status:         models.SubscriptionActive,
		CutoffDay:      1,
	}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}

	return subscription
}

// pilotMembership crea una membresía para el email indicado.
func pilotMembership(t *testing.T, client *laraveltest.Client, organizationID, programID int64, email, status string, userID *int64) models.OrganizationMembership {
	t.Helper()

	membership := models.OrganizationMembership{
		BenefitProgramID: programID,
		OrganizationID:   organizationID,
		UserID:           userID,
		Email:            email,
		Status:           status,
	}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	return membership
}

// pilotBase crea empresa, programa, suscripción activa y membresía activa.
func pilotBase(t *testing.T, client *laraveltest.Client, user models.User) (models.Organization, models.BenefitProgram, models.Subscription, models.OrganizationMembership) {
	t.Helper()

	organization, program := pilotOrganization(t, client)
	subscription := pilotSubscription(t, client, organization.ID)
	membership := pilotMembership(t, client, organization.ID, program.ID, user.Email, models.MembershipActive, &user.ID)

	return organization, program, subscription, membership
}
