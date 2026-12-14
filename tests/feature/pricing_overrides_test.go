package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOrganizationOverrideAppliesOnlyToThatOrganization(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	first, _, firstSubscription := pricingBase(t, client, 5)
	_, _, secondSubscription := pricingBase(t, client, 5)

	firstID := first.ID
	values := pricingPlanValues(300000, 15, 10000, "2026-11-01")
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/subscriptions/%d/pricing", firstID), values).
		AssertRedirect("/admin/subscriptions")

	firstRecord := pricingClosePeriod(t, client, firstSubscription)
	if firstRecord.Amount != 300000 {
		t.Fatalf("importe de la organización con acuerdo = %d, se esperaba 300000", firstRecord.Amount)
	}

	secondRecord := pricingClosePeriod(t, client, secondSubscription)
	if secondRecord.Amount != 150000 {
		t.Fatalf("importe de la organización sin acuerdo = %d, se esperaba 150000", secondRecord.Amount)
	}
}

func TestOrganizationOverrideCanTargetAProgramKind(t *testing.T) {
	client := tests.New(t)
	organization, _ := pricingOrganization(t, client, 0)
	subscription := pricingSubscription(t, client, organization.ID, models.BillingIntervalMonthly)

	customers := models.BenefitProgram{OrganizationID: organization.ID, Kind: models.ProgramCustomers, Name: "Clientes"}
	if err := model.Create(client.Context(), &customers); err != nil {
		t.Fatal(err)
	}

	for i := range 20 {
		pilotMembership(t, client, organization.ID, customers.ID, fmt.Sprintf("cliente-%d@example.com", i), models.MembershipActive, nil)
	}

	organizationID := organization.ID
	if err := model.Create(client.Context(), &models.PricingPlan{
		OrganizationID:        &organizationID,
		MinimumFee:            150000,
		IncludedMembers:       15,
		PricePerMember:        10000,
		AnnualDiscountPercent: 10,
		ProtectionMonths:      12,
		Currency:              models.PlanCurrencyPYG,
	}); err != nil {
		t.Fatal(err)
	}

	kind := models.ProgramCustomers
	if err := model.Create(client.Context(), &models.PricingPlan{
		OrganizationID:        &organizationID,
		BenefitProgramKind:    &kind,
		MinimumFee:            150000,
		IncludedMembers:       15,
		PricePerMember:        20000,
		AnnualDiscountPercent: 10,
		ProtectionMonths:      12,
		Currency:              models.PlanCurrencyPYG,
	}); err != nil {
		t.Fatal(err)
	}

	record := pricingClosePeriod(t, client, subscription)
	// 150.000 + 5 excedentes × 20.000 = 250.000.
	if record.Amount != 250000 {
		t.Fatalf("importe = %d, se esperaba 250000", record.Amount)
	}
}
