package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/services/billing"
	"app/tests"
)

// pricingOrganization crea una institución con programa y el número indicado de
// colaboradores activos.
func pricingOrganization(t *testing.T, client *laraveltest.Client, members int) (models.Organization, models.BenefitProgram) {
	t.Helper()

	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa " + str.Random(6),
		LegalName:       "Empresa Precios SA",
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

	for i := range members {
		pilotMembership(t, client, organization.ID, program.ID, fmt.Sprintf("miembro-%d-%s@example.com", i, str.Random(6)), models.MembershipActive, nil)
	}

	return organization, program
}

// pricingSubscription crea la suscripción activa de la institución.
func pricingSubscription(t *testing.T, client *laraveltest.Client, organizationID int64, interval string) models.Subscription {
	t.Helper()

	subscription := models.Subscription{
		OrganizationID:  organizationID,
		Status:          models.SubscriptionActive,
		CutoffDay:       1,
		BillingInterval: interval,
	}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}

	return subscription
}

// pricingBase crea institución con colaboradores y suscripción activa.
func pricingBase(t *testing.T, client *laraveltest.Client, members int) (models.Organization, models.BenefitProgram, models.Subscription) {
	t.Helper()

	organization, program := pricingOrganization(t, client, members)
	subscription := pricingSubscription(t, client, organization.ID, models.BillingIntervalMonthly)

	return organization, program, subscription
}

// pricingPlanValues construye el formulario de tarifa con los valores indicados.
func pricingPlanValues(minimumFee, included, pricePerMember int64, startsAt string) url.Values {
	values := url.Values{
		"minimum_fee":             {fmt.Sprint(minimumFee)},
		"included_members":        {fmt.Sprint(included)},
		"price_per_member":        {fmt.Sprint(pricePerMember)},
		"annual_discount_percent": {"10"},
		"protection_months":       {"12"},
		"currency":                {models.PlanCurrencyPYG},
	}
	if startsAt != "" {
		values.Set("starts_at", startsAt)
	}

	return values
}

// pricingCreatePlan crea una versión de tarifa directamente en la base.
func pricingCreatePlan(t *testing.T, client *laraveltest.Client, plan models.PricingPlan) models.PricingPlan {
	t.Helper()

	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}

	return plan
}

// pricingClosePeriod cierra un período mensual con los colaboradores al corte.
func pricingClosePeriod(t *testing.T, client *laraveltest.Client, subscription models.Subscription) models.BillingRecord {
	t.Helper()

	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0).AddDate(0, 0, -1)

	period := models.BillingPeriod{
		SubscriptionID: subscription.ID,
		StartsOn:       start,
		EndsOn:         end,
		Status:         models.BillingPeriodOpen,
	}
	if err := model.Create(client.Context(), &period); err != nil {
		t.Fatal(err)
	}

	record, err := billing.ClosePeriod(client.Context(), period.ID, start.AddDate(0, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if record == nil {
		t.Fatal("el período no generó registro")
	}

	return *record
}

// pricingFeatureClient prepara un cliente con un superadministrador.
func pricingFeatureClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t)
}
