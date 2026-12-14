package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/billing"
	"app/tests"
)

func TestClosePeriodBillsEachProgramWithItsOwnRate(t *testing.T) {
	client := tests.New(t)
	organization, employees := pilotOrganization(t, client)
	subscription := pilotSubscription(t, client, organization.ID)

	customers := models.BenefitProgram{OrganizationID: organization.ID, Kind: models.ProgramCustomers, Name: "Clientes"}
	if err := model.Create(client.Context(), &customers); err != nil {
		t.Fatal(err)
	}

	orgID := organization.ID
	if err := model.Create(client.Context(), &models.PricingPlan{OrganizationID: &orgID, MinimumFee: 150000, IncludedMembers: 15, PricePerMember: 10000}); err != nil {
		t.Fatal(err)
	}
	customersKind := models.ProgramCustomers
	if err := model.Create(client.Context(), &models.PricingPlan{
		OrganizationID:     &orgID,
		BenefitProgramKind: &customersKind,
		MinimumFee:         150000,
		IncludedMembers:    15,
		PricePerMember:     15000,
	}); err != nil {
		t.Fatal(err)
	}

	for i := range 2 {
		pilotMembership(t, client, organization.ID, employees.ID, fmt.Sprintf("empleado-%d@example.com", i), models.MembershipActive, nil)
	}
	for i := range 20 {
		pilotMembership(t, client, organization.ID, customers.ID, fmt.Sprintf("cliente-%d@example.com", i), models.MembershipActive, nil)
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
	if record == nil || record.LineItems == nil || len(*record.LineItems) != 3 {
		t.Fatalf("se esperaban mínimo y dos líneas de programa: %+v", record)
	}
	if record.BillableMembers != 22 {
		t.Fatalf("miembros facturables = %d, se esperaban 22", record.BillableMembers)
	}
	// Mínimo Gs. 150.000 (15 incluidos) + clientes 5 × 15.000 + empleados 2 × 10.000.
	if record.Amount != 245000 {
		t.Fatalf("importe = %d, se esperaba 245000", record.Amount)
	}

	byKind := map[string]models.BillingLineItem{}
	for _, line := range *record.LineItems {
		byKind[line.Kind] = line
	}
	if byKind[billing.LineKindMinimum].Subtotal != 150000 {
		t.Fatalf("línea mínima = %+v, se esperaba 150000", byKind[billing.LineKindMinimum])
	}
	if byKind[models.ProgramEmployees].PricePerMember != 10000 {
		t.Fatalf("tarifa de empleados = %d, se esperaba 10000", byKind[models.ProgramEmployees].PricePerMember)
	}
	if byKind[models.ProgramCustomers].PricePerMember != 15000 {
		t.Fatalf("la tarifa particular del programa debe prevalecer: %d", byKind[models.ProgramCustomers].PricePerMember)
	}

	// Reintentar no duplica el registro.
	again, err := billing.ClosePeriod(client.Context(), period.ID, start.AddDate(0, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if again == nil || again.ID != record.ID {
		t.Fatalf("el reintento debe devolver el mismo registro: %+v", again)
	}
	count, err := model.Query[models.BillingRecord]().WhereEq("billing_period_id", period.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("registros = %d, se esperaba 1", count)
	}

	// Cambios posteriores no alteran el historial.
	if err := model.Create(client.Context(), &models.PricingPlan{OrganizationID: &orgID, PricePerMember: 20000}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("organization_memberships").
		WhereEq("organization_id", organization.ID).
		Update(client.Context(), db.Values{"status": models.MembershipSuspended}); err != nil {
		t.Fatal(err)
	}

	fresh, err := model.Fresh(client.Context(), record)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Amount != 245000 || fresh.BillableMembers != 22 {
		t.Fatalf("el registro cambió después del cierre: %+v", fresh)
	}
}

func TestClosePeriodWithoutHistoricalDataWaitsForManualReview(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	organization, program := pilotOrganization(t, client)
	subscription := pilotSubscription(t, client, organization.ID)

	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	changedAt := start.AddDate(0, 1, 4)

	membership := pilotMembership(t, client, organization.ID, program.ID, "tardio@example.com", models.MembershipSuspended, nil)
	if err := model.Update(client.Context(), &membership, db.Values{
		"suspended_at": changedAt,
	}); err != nil {
		t.Fatal(err)
	}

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
	if record == nil || record.Status != models.BillingRecordPendingReview {
		t.Fatalf("se esperaba un registro pendiente de revisión: %+v", record)
	}
	if record.Amount != 0 {
		t.Fatalf("un cierre pendiente no debe inventar importe: %d", record.Amount)
	}

	freshPeriod, err := model.Query[models.BillingPeriod]().Find(client.Context(), period.ID)
	if err != nil {
		t.Fatal(err)
	}
	if freshPeriod.Status != models.BillingPeriodPendingReview {
		t.Fatalf("estado del período = %q, se esperaba pending_review", freshPeriod.Status)
	}

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/billing/%d/confirm", record.ID), url.Values{
			"amount": {"12000"},
			"note":   {"Reconstruido con el padrón histórico"},
		}).AssertRedirect("/admin/billing")

	freshRecord, err := model.Query[models.BillingRecord]().Find(client.Context(), record.ID)
	if err != nil {
		t.Fatal(err)
	}
	if freshRecord.Status != models.BillingRecordIssued || freshRecord.Amount != 12000 {
		t.Fatalf("el registro confirmado quedó inesperado: %+v", freshRecord)
	}
	if freshRecord.ConfirmedBy == nil || *freshRecord.ConfirmedBy != admin.ID || freshRecord.ConfirmedAt == nil {
		t.Fatal("la confirmación debe conservar autor y fecha")
	}

	closedPeriod, err := model.Query[models.BillingPeriod]().Find(client.Context(), period.ID)
	if err != nil {
		t.Fatal(err)
	}
	if closedPeriod.Status != models.BillingPeriodClosed {
		t.Fatalf("estado del período = %q, se esperaba closed", closedPeriod.Status)
	}

	// Un registro ya emitido no se puede confirmar otra vez.
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/billing/%d/confirm", record.ID), url.Values{"amount": {"1"}}).
		AssertStatus(409)
}

func TestClosePeriodDoesNotUseCurrentRoster(t *testing.T) {
	client := tests.New(t)
	organization, program := pilotOrganization(t, client)
	subscription := pilotSubscription(t, client, organization.ID)

	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	cutoff := start.AddDate(0, 1, -1)
	afterCutoff := cutoff.AddDate(0, 0, 5)

	original := pilotMembership(t, client, organization.ID, program.ID, "original@example.com", models.MembershipActive, nil)
	if err := model.Update(client.Context(), &original, db.Values{"activated_at": start}); err != nil {
		t.Fatal(err)
	}

	// Membresías activadas después del corte no deben contarse.
	late := pilotMembership(t, client, organization.ID, program.ID, "posterior@example.com", models.MembershipActive, nil)
	if err := model.Update(client.Context(), &late, db.Values{"activated_at": afterCutoff}); err != nil {
		t.Fatal(err)
	}

	period := models.BillingPeriod{
		SubscriptionID: subscription.ID,
		StartsOn:       start,
		EndsOn:         cutoff,
		Status:         models.BillingPeriodOpen,
	}
	if err := model.Create(client.Context(), &period); err != nil {
		t.Fatal(err)
	}

	record, err := billing.ClosePeriod(client.Context(), period.ID, start.AddDate(0, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if record == nil || record.BillableMembers != 1 {
		t.Fatalf("miembros al corte = %+v, se esperaba 1", record)
	}
}

func TestPaymentsAccumulateAndKeepReference(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	organization, _ := pilotOrganization(t, client)
	subscription := pilotSubscription(t, client, organization.ID)

	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	period := models.BillingPeriod{
		SubscriptionID: subscription.ID,
		StartsOn:       start,
		EndsOn:         start.AddDate(0, 1, -1),
		Status:         models.BillingPeriodClosed,
	}
	if err := model.Create(client.Context(), &period); err != nil {
		t.Fatal(err)
	}
	record := models.BillingRecord{
		BillingPeriodID: period.ID,
		BillableMembers: 10,
		PricePerMember:  10000,
		Amount:          100000,
		Status:          models.BillingRecordIssued,
		IsInternal:      true,
	}
	if err := model.Create(client.Context(), &record); err != nil {
		t.Fatal(err)
	}

	acting := client.ActingAs(&admin)
	acting.Post(fmt.Sprintf("/admin/billing/%d/payments", record.ID), url.Values{
		"amount":    {"40000"},
		"paid_on":   {"2026-12-05"},
		"method":    {models.PaymentTransfer},
		"reference": {"TRF-001"},
	}).AssertRedirect("/admin/billing")

	loaded, err := model.Query[models.BillingRecord]().WhereEq("id", record.ID).With("payments").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.PaymentStatus() != models.BillingStatusPartial {
		t.Fatalf("estado de pago = %q, se esperaba partial", loaded.PaymentStatus())
	}
	if len(loaded.Payments) != 1 || loaded.Payments[0].Reference == nil || *loaded.Payments[0].Reference != "TRF-001" {
		t.Fatalf("el pago debe conservar la referencia: %+v", loaded.Payments)
	}

	acting.Post(fmt.Sprintf("/admin/billing/%d/payments", record.ID), url.Values{
		"amount":  {"60000"},
		"paid_on": {"2026-12-06"},
		"method":  {models.PaymentTransfer},
	}).AssertRedirect("/admin/billing")

	loaded, err = model.Query[models.BillingRecord]().WhereEq("id", record.ID).With("payments").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.PaymentStatus() != models.BillingStatusPaid {
		t.Fatalf("estado de pago = %q, se esperaba paid", loaded.PaymentStatus())
	}
}
