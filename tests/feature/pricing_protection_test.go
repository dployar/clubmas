package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/billing"
	"app/tests"
)

func TestProtectedConditionsPrevailOverTheGlobalRate(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	organization, _, subscription := pricingBase(t, client, 5)
	observedAt := time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC)

	// Las condiciones contratadas quedan protegidas 12 meses.
	protectedUntil := observedAt.AddDate(0, 12, 0)
	snapshot := billing.Terms{
		PlanID:                1,
		MinimumFee:            200000,
		IncludedMembers:       15,
		PricePerMember:        10000,
		AnnualDiscountPercent: 10,
		ProtectionMonths:      12,
		Currency:              models.PlanCurrencyPYG,
	}.Snapshot()
	if err := model.Update(client.Context(), &subscription, db.Values{"protected_until": protectedUntil, "terms_snapshot": snapshot}); err != nil {
		t.Fatal(err)
	}

	// La tarifa global cambia, pero la organización conserva la contratada.
	client.ActingAs(&admin).Post("/admin/pricing", pricingPlanValues(400000, 15, 20000, "2026-11-01")).AssertRedirect("/admin/subscriptions")

	terms, err := billing.ResolveForSubscription(client.Context(), &subscription, models.ProgramEmployees, observedAt)
	if err != nil {
		t.Fatal(err)
	}
	if terms.MinimumFee != 200000 {
		t.Fatalf("mínimo aplicado = %d, se esperaba el protegido 200000", terms.MinimumFee)
	}

	// Al vencer la protección vuelve a regir la tarifa global.
	after := protectedUntil.AddDate(0, 0, 1)
	terms, err = billing.ResolveForSubscription(client.Context(), &subscription, models.ProgramEmployees, after)
	if err != nil {
		t.Fatal(err)
	}
	if terms.MinimumFee != 400000 {
		t.Fatalf("mínimo aplicado = %d, se esperaba la tarifa global 400000", terms.MinimumFee)
	}

	_ = organization
}

func TestAcceptanceProtectsTheContractedConditions(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	organization, _ := pricingOrganization(t, client, 3)

	trialEnd := time.Now().AddDate(0, 0, 2)
	subscription := models.Subscription{
		OrganizationID: organization.ID,
		Status:         models.SubscriptionTrialing,
		TrialEndsAt:    &trialEnd,
		CutoffDay:      1,
	}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}

	recordSubscriptionContractFixture(t, client, organization, admin)
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/subscriptions/%d/accept", organization.ID), nil).
		AssertRedirect("/admin/subscriptions")

	fresh, err := model.Query[models.Subscription]().Find(client.Context(), subscription.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.ProtectedUntil == nil {
		t.Fatal("la aceptación debe fijar el fin de la protección")
	}
	if fresh.TermsSnapshot == nil {
		t.Fatal("la aceptación debe guardar el snapshot de condiciones")
	}
	if fresh.ProtectedUntil.Before(time.Now().AddDate(0, 11, 0)) {
		t.Fatalf("la protección debe durar 12 meses, termina %v", fresh.ProtectedUntil)
	}
}
