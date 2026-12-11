package unit_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/services/billing"
	"app/tests"
)

func TestBillingCountsOnlyActiveMemberships(t *testing.T) {
	client := tests.New(t)
	organization, program, subscription := billingBase(t, client)

	for i := range 120 {
		status := models.MembershipActive
		if i >= 100 {
			status = models.MembershipSuspended
		}
		membership := models.OrganizationMembership{
			BenefitProgramID: program.ID,
			OrganizationID:   organization.ID,
			Email:            fmt.Sprintf("miembro-%03d@example.com", i),
			Status:           status,
		}
		if err := model.Create(client.Context(), &membership); err != nil {
			t.Fatal(err)
		}
	}

	orgID := organization.ID
	kind := models.ProgramEmployees
	if err := model.Create(client.Context(), &models.PricingPlan{
		OrganizationID:     &orgID,
		BenefitProgramKind: &kind,
		PricePerMember:     10000,
	}); err != nil {
		t.Fatal(err)
	}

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
	if record.BillableMembers != 100 {
		t.Fatalf("miembros facturables = %d, se esperaban 100", record.BillableMembers)
	}
	if record.Amount != 1000000 {
		t.Fatalf("importe = %d, se esperaba 1000000", record.Amount)
	}
	if !record.IsInternal {
		t.Fatal("el registro debe marcarse como interno")
	}
}

func TestClosedBillingPeriodKeepsItsPrice(t *testing.T) {
	client := tests.New(t)
	organization, program, subscription := billingBase(t, client)
	_ = program

	orgID := organization.ID
	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	firstEnd := start.AddDate(0, 1, 0)

	first := models.PricingPlan{
		OrganizationID: &orgID,
		PricePerMember: 10000,
		StartsAt:       &start,
		EndsAt:         &firstEnd,
	}
	if err := model.Create(client.Context(), &first); err != nil {
		t.Fatal(err)
	}

	periodOne := models.BillingPeriod{SubscriptionID: subscription.ID, StartsOn: start, EndsOn: start.AddDate(0, 1, -1), Status: models.BillingPeriodOpen}
	if err := model.Create(client.Context(), &periodOne); err != nil {
		t.Fatal(err)
	}
	recordOne, err := billing.ClosePeriod(client.Context(), periodOne.ID, firstEnd)
	if err != nil {
		t.Fatal(err)
	}

	second := models.PricingPlan{
		OrganizationID: &orgID,
		PricePerMember: 12000,
		StartsAt:       &firstEnd,
	}
	if err := model.Create(client.Context(), &second); err != nil {
		t.Fatal(err)
	}

	periodTwo := models.BillingPeriod{SubscriptionID: subscription.ID, StartsOn: firstEnd, EndsOn: firstEnd.AddDate(0, 1, -1), Status: models.BillingPeriodOpen}
	if err := model.Create(client.Context(), &periodTwo); err != nil {
		t.Fatal(err)
	}
	recordTwo, err := billing.ClosePeriod(client.Context(), periodTwo.ID, firstEnd.AddDate(0, 1, 0))
	if err != nil {
		t.Fatal(err)
	}

	freshOne, err := model.Fresh(client.Context(), recordOne)
	if err != nil {
		t.Fatal(err)
	}
	if freshOne.PricePerMember != 10000 {
		t.Fatalf("el período cerrado cambió su tarifa: %d", freshOne.PricePerMember)
	}
	if recordTwo.PricePerMember != 12000 {
		t.Fatalf("el nuevo período usa %d, se esperaba 12000", recordTwo.PricePerMember)
	}
}

func billingBase(t *testing.T, client *laraveltest.Client) (models.Organization, models.BenefitProgram, models.Subscription) {
	t.Helper()

	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa facturación",
		LegalName:       "Empresa Facturación SA",
		TaxID:           "800-" + str.Random(6),
		ContactName:     "Admin",
		Email:           str.Random(10) + "@example.com",
		Phone:           "0981000000",
		Status:          models.OrganizationActive,
		EnrollmentToken: str.Random(32),
	}
	if err := model.Create(client.Context(), &organization); err != nil {
		t.Fatal(err)
	}

	program := models.BenefitProgram{OrganizationID: organization.ID, Kind: models.ProgramEmployees, Name: "Empleados"}
	if err := model.Create(client.Context(), &program); err != nil {
		t.Fatal(err)
	}

	subscription := models.Subscription{OrganizationID: organization.ID, Status: models.SubscriptionActive, CutoffDay: 1}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}

	return organization, program, subscription
}
