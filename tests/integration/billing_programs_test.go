package unit_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/services/billing"
	"app/tests"
)

func TestMultiProgramBillingAppliesOneMinimum(t *testing.T) {
	client := tests.New(t)
	organization, employees, subscription := billingBase(t, client)

	customers := models.BenefitProgram{OrganizationID: organization.ID, Kind: models.ProgramCustomers, Name: "Clientes"}
	if err := model.Create(client.Context(), &customers); err != nil {
		t.Fatal(err)
	}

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

	customersKind := models.ProgramCustomers
	if err := model.Create(client.Context(), &models.PricingPlan{
		OrganizationID:        &orgID,
		BenefitProgramKind:    &customersKind,
		MinimumFee:            150000,
		IncludedMembers:       15,
		PricePerMember:        15000,
		AnnualDiscountPercent: 10,
		ProtectionMonths:      12,
		Currency:              models.PlanCurrencyPYG,
	}); err != nil {
		t.Fatal(err)
	}

	for i := range 20 {
		pilotMembershipForBilling(t, client, organization.ID, customers.ID, fmt.Sprintf("cliente-%d@example.com", i), models.MembershipActive)
	}
	for i := range 2 {
		pilotMembershipForBilling(t, client, organization.ID, employees.ID, fmt.Sprintf("empleado-%d@example.com", i), models.MembershipActive)
	}

	record := closeMonthlyPeriod(t, client, subscription)

	// 150.000 de mínimo + clientes 5 × 15.000 + empleados 2 × 10.000.
	if record.Amount != 245000 {
		t.Fatalf("importe = %d, se esperaba 245000", record.Amount)
	}
	if record.LineItems == nil || len(*record.LineItems) != 3 {
		t.Fatalf("se esperaban tres líneas: %+v", record.LineItems)
	}

	minimumLines := 0
	for _, line := range *record.LineItems {
		if line.Kind == billing.LineKindMinimum {
			minimumLines++
		}
	}
	if minimumLines != 1 {
		t.Fatalf("líneas mínimas = %d, se esperaba una sola", minimumLines)
	}
}
