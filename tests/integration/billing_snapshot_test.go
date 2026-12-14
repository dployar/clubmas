package unit_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/services/billing"
	"app/tests"
)

func TestClosedRecordKeepsItsSnapshotAfterTheRateChanges(t *testing.T) {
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
		pilotMembershipForBilling(t, client, organization.ID, program.ID, fmt.Sprintf("miembro-%d@example.com", i), models.MembershipActive)
	}

	record := closeMonthlyPeriod(t, client, subscription)
	if record.TermsSnapshot == nil {
		t.Fatal("el registro debe guardar el snapshot de condiciones")
	}
	if record.Amount != 200000 {
		t.Fatalf("importe = %d, se esperaba 200000", record.Amount)
	}

	// Cambia la tarifa global: el registro cerrado no se reescribe.
	if err := model.Create(client.Context(), &models.PricingPlan{
		MinimumFee:            500000,
		IncludedMembers:       10,
		PricePerMember:        25000,
		AnnualDiscountPercent: 20,
		ProtectionMonths:      12,
		Currency:              models.PlanCurrencyPYG,
	}); err != nil {
		t.Fatal(err)
	}

	fresh, err := model.Query[models.BillingRecord]().Find(client.Context(), record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Amount != 200000 || fresh.TermsSnapshot == nil {
		t.Fatalf("el registro cambió tras el cambio de tarifa: %+v", fresh)
	}
	if minimum := (*fresh.TermsSnapshot)["minimum_fee"]; fmt.Sprint(minimum) != "150000" {
		t.Fatalf("el snapshot del mínimo cambió: %v", minimum)
	}
}

func TestSnapshotRejectsSerializationOfInvalidTerms(t *testing.T) {
	terms := billing.Terms{MinimumFee: -1, PricePerMember: 10000, ProtectionMonths: 12, AnnualDiscountPercent: 10, Currency: models.PlanCurrencyPYG}
	if err := terms.Validate(); err == nil {
		t.Fatal("las condiciones con importes negativos no deben validar")
	}
}
