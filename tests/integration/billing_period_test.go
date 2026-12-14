package unit_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/services/billing"
	"app/tests"
)

func TestClosePeriodBuildsTheMinimumAndMembersLines(t *testing.T) {
	client := tests.New(t)
	organization, program, subscription := billingBase(t, client)

	orgID := organization.ID
	if err := model.Create(client.Context(), &models.PricingPlan{
		OrganizationID:        &orgID,
		MinimumFee:            150000,
		IncludedMembers:       15,
		PricePerMember:        10000,
		AnnualDiscountPercent: 10,
		ProtectionMonths:      12,
		Currency:              models.PlanCurrencyPYG,
	}); err != nil {
		t.Fatal(err)
	}

	for i := range 20 {
		pilotMembershipForBilling(t, client, organization.ID, program.ID, fmt.Sprintf("activo-%d@example.com", i), models.MembershipActive)
	}
	for i := range 4 {
		pilotMembershipForBilling(t, client, organization.ID, program.ID, fmt.Sprintf("suspendido-%d@example.com", i), models.MembershipSuspended)
	}

	record := closeMonthlyPeriod(t, client, subscription)
	if record.BillableMembers != 20 {
		t.Fatalf("miembros facturables = %d, se esperaban solo los activos (20)", record.BillableMembers)
	}
	if record.Amount != 200000 {
		t.Fatalf("importe = %d, se esperaba 200000", record.Amount)
	}
	if record.LineItems == nil || len(*record.LineItems) != 2 {
		t.Fatalf("se esperaban mínimo y excedente: %+v", record.LineItems)
	}

	byKind := map[string]models.BillingLineItem{}
	for _, line := range *record.LineItems {
		byKind[line.Kind] = line
	}
	if byKind[billing.LineKindMinimum].Subtotal != 150000 {
		t.Fatalf("mínimo inesperado: %+v", byKind[billing.LineKindMinimum])
	}
	if byKind[models.ProgramEmployees].BillableMembers != 5 || byKind[models.ProgramEmployees].Subtotal != 50000 {
		t.Fatalf("excedente inesperado: %+v", byKind[models.ProgramEmployees])
	}
}

func TestClosePeriodUsesTheOrganizationRateInsteadOfConstants(t *testing.T) {
	client := tests.New(t)
	organization, _, subscription := billingBase(t, client)

	orgID := organization.ID
	if err := model.Create(client.Context(), &models.PricingPlan{
		OrganizationID:        &orgID,
		MinimumFee:            250000,
		IncludedMembers:       30,
		PricePerMember:        25000,
		AnnualDiscountPercent: 10,
		ProtectionMonths:      12,
		Currency:              models.PlanCurrencyPYG,
	}); err != nil {
		t.Fatal(err)
	}

	record := closeMonthlyPeriod(t, client, subscription)
	if record.Amount != 250000 {
		t.Fatalf("importe = %d, se esperaba el mínimo configurado 250000", record.Amount)
	}
}

func closeMonthlyPeriod(t *testing.T, client *laraveltest.Client, subscription models.Subscription) models.BillingRecord {
	t.Helper()

	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	period := models.BillingPeriod{
		SubscriptionID: subscription.ID,
		StartsOn:       start,
		EndsOn:         start.AddDate(0, 1, -1),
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

func pilotMembershipForBilling(t *testing.T, client *laraveltest.Client, organizationID, programID int64, email, status string) {
	t.Helper()

	membership := models.OrganizationMembership{
		BenefitProgramID: programID,
		OrganizationID:   organizationID,
		Email:            email,
		Status:           status,
	}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}
}
