package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/billing"
	"app/tests"
)

// TestQuickstartScenarios recorre los escenarios de quickstart.md de punta a
// punta: tarifa base, facturación con mínimo, historial inmutable, acuerdo
// particular, protección, prueba, pago anual y permisos.
func TestQuickstartScenarios(t *testing.T) {
	client := tests.New(t)
	superadmin := client.Create(factories.User.State(factories.Superadmin))
	acting := client.ActingAs(&superadmin)

	// 1. Configurar la tarifa base.
	acting.Post("/admin/pricing", pricingPlanValues(150000, 15, 10000, "2026-11-01")).AssertRedirect("/admin/subscriptions")

	// 2. Facturación con mínimo.
	small, _, smallSubscription := pricingBase(t, client, 5)
	large, _, largeSubscription := pricingBase(t, client, 20)

	if amount := pricingClosePeriod(t, client, smallSubscription).Amount; amount != 150000 {
		t.Fatalf("organización con 5 colaboradores = %d, se esperaba 150000", amount)
	}
	largeRecord := pricingClosePeriod(t, client, largeSubscription)
	if largeRecord.Amount != 200000 {
		t.Fatalf("organización con 20 colaboradores = %d, se esperaba 200000", largeRecord.Amount)
	}

	// 3. Un cambio de tarifa no reescribe el pasado.
	acting.Post("/admin/pricing", pricingPlanValues(180000, 15, 10000, "2027-01-01")).AssertRedirect("/admin/subscriptions")

	unchanged, err := model.Query[models.BillingRecord]().Find(client.Context(), largeRecord.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged.Amount != 200000 {
		t.Fatalf("el registro cerrado cambió a %d", unchanged.Amount)
	}

	january := models.BillingPeriod{
		SubscriptionID: largeSubscription.ID,
		StartsOn:       time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC),
		EndsOn:         time.Date(2027, time.January, 31, 0, 0, 0, 0, time.UTC),
		Status:         models.BillingPeriodOpen,
	}
	if err := model.Create(client.Context(), &january); err != nil {
		t.Fatal(err)
	}
	februaryRecord, err := billing.ClosePeriod(client.Context(), january.ID, time.Date(2027, time.February, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if februaryRecord.Amount != 230000 {
		t.Fatalf("período nuevo = %d, se esperaba 230000 con la tarifa nueva", februaryRecord.Amount)
	}

	// 4. Acuerdo particular: solo cambia la facturación de esa organización.
	acting.Post(
		fmt.Sprintf("/admin/subscriptions/%d/pricing", small.ID),
		pricingPlanValues(300000, 15, 10000, "2026-12-01"),
	).AssertRedirect("/admin/subscriptions")

	smallDecember := models.BillingPeriod{
		SubscriptionID: smallSubscription.ID,
		StartsOn:       time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC),
		EndsOn:         time.Date(2027, time.January, 31, 0, 0, 0, 0, time.UTC),
		Status:         models.BillingPeriodOpen,
	}
	if err := model.Create(client.Context(), &smallDecember); err != nil {
		t.Fatal(err)
	}
	overrideRecord, err := billing.ClosePeriod(client.Context(), smallDecember.ID, time.Date(2027, time.February, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if overrideRecord.Amount != 300000 {
		t.Fatalf("acuerdo particular = %d, se esperaba 300000", overrideRecord.Amount)
	}

	// 5. Protección de la tarifa contratada.
	protectedOrganization, _ := pricingOrganization(t, client, 5)
	trialEnd := time.Now().AddDate(0, 0, 3)
	protectedSubscription := models.Subscription{
		OrganizationID: protectedOrganization.ID,
		Status:         models.SubscriptionTrialing,
		TrialEndsAt:    &trialEnd,
		CutoffDay:      1,
	}
	if err := model.Create(client.Context(), &protectedSubscription); err != nil {
		t.Fatal(err)
	}
	recordSubscriptionContractFixture(t, client, protectedOrganization, superadmin)
	acting.ActingAs(&superadmin).Post(fmt.Sprintf("/admin/subscriptions/%d/accept", protectedOrganization.ID), nil).AssertRedirect("/admin/subscriptions")

	freshProtected, err := model.Query[models.Subscription]().Find(client.Context(), protectedSubscription.ID)
	if err != nil {
		t.Fatal(err)
	}
	if freshProtected.ProtectedUntil == nil || freshProtected.TermsSnapshot == nil {
		t.Fatal("la aceptación debe guardar la protección y el snapshot")
	}

	actedGlobal, err := billing.ResolveOrganization(client.Context(), protectedOrganization.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	// Una tarifa global posterior no altera lo contratado mientras dura la protección.
	acting.Post("/admin/pricing", pricingPlanValues(500000, 10, 25000, "2027-06-01")).AssertRedirect("/admin/subscriptions")

	during := time.Date(2027, time.August, 1, 0, 0, 0, 0, time.UTC)
	globalDuring, err := billing.ResolveOrganization(client.Context(), protectedOrganization.ID, during)
	if err != nil {
		t.Fatal(err)
	}
	if globalDuring.MinimumFee != 500000 {
		t.Fatalf("la tarifa global nueva = %d, se esperaba 500000", globalDuring.MinimumFee)
	}

	terms, err := billing.ResolveForSubscription(client.Context(), &freshProtected, models.ProgramEmployees, during)
	if err != nil {
		t.Fatal(err)
	}
	if terms.MinimumFee != actedGlobal.MinimumFee {
		t.Fatalf("durante la protección debe regir la tarifa contratada: %d", terms.MinimumFee)
	}

	afterProtection, err := billing.ResolveForSubscription(client.Context(), &freshProtected, models.ProgramEmployees, freshProtected.ProtectedUntil.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if afterProtection.MinimumFee != 500000 {
		t.Fatalf("al vencer la protección debe regir la tarifa global: %d", afterProtection.MinimumFee)
	}

	// 6. Prueba gratuita de 30 días.
	newcomer, _ := pricingOrganization(t, client, 2)
	acting.Post(fmt.Sprintf("/admin/subscriptions/%d/trial", newcomer.ID), nil).AssertRedirect("/admin/subscriptions")
	newcomerSubscription, err := model.Query[models.Subscription]().WhereEq("organization_id", newcomer.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if newcomerSubscription.TrialEndsAt == nil ||
		newcomerSubscription.TrialEndsAt.Sub(*newcomerSubscription.TrialStartedAt) < 29*24*time.Hour {
		t.Fatalf("la prueba debe durar 30 días: %+v", newcomerSubscription)
	}

	// 7. Pago anual con descuento.
	annual, _, _ := pricingBase(t, client, 20)
	acting.Post(
		fmt.Sprintf("/admin/subscriptions/%d/pricing", annual.ID),
		pricingPlanValues(150000, 15, 10000, "2026-12-01"),
	).AssertRedirect("/admin/subscriptions")
	acting.Post(fmt.Sprintf("/admin/subscriptions/%d/annual-payment", annual.ID), nil).AssertRedirect("/admin/subscriptions")

	annualSubscription, err := model.Query[models.Subscription]().WhereEq("organization_id", annual.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if annualSubscription.AnnualPrepaidAt == nil || annualSubscription.BillingInterval != models.BillingIntervalAnnual {
		t.Fatalf("el pago anual no quedó registrado: %+v", annualSubscription)
	}

	annualPeriod := models.BillingPeriod{
		SubscriptionID: annualSubscription.ID,
		StartsOn:       time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
		EndsOn:         time.Date(2027, time.November, 30, 0, 0, 0, 0, time.UTC),
		Status:         models.BillingPeriodOpen,
	}
	if err := model.Create(client.Context(), &annualPeriod); err != nil {
		t.Fatal(err)
	}
	annualRecord, err := billing.ClosePeriod(client.Context(), annualPeriod.ID, time.Date(2027, time.December, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	// Contrato anual: 12 meses × 200.000 = 2.400.000; descuento 10 % = 2.160.000.
	if annualRecord.Amount != 2160000 {
		t.Fatalf("importe anual = %d, se esperaba 2160000", annualRecord.Amount)
	}

	// 8. Permisos y aislamiento.
	organizationAdmin := createOrganizationAdmin(t, client, small)
	client.ActingAs(&organizationAdmin).
		Post("/admin/pricing", pricingPlanValues(1, 1, 1, "2026-12-01")).
		AssertStatus(403)

	client.ActingAs(&organizationAdmin).Get("/organization/subscription").AssertOK()

	_ = large
}
