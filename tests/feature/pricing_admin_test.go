package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/billing"
	"app/tests"
)

func TestSuperadminCreatesAVersionedGlobalRate(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	values := pricingPlanValues(200000, 20, 12000, "2026-12-01")
	values.Set("notes", "Ajuste de lanzamiento")

	client.ActingAs(&admin).Post("/admin/pricing", values).AssertRedirect("/admin/subscriptions")

	plans, err := model.Query[models.PricingPlan]().OrderByDesc("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 {
		t.Fatalf("tarifas = %d, se esperaba 1", len(plans))
	}

	plan := plans[0]
	if plan.OrganizationID != nil || plan.BenefitProgramKind != nil {
		t.Fatal("la tarifa global no debe tener alcance particular")
	}
	if plan.MinimumFee != 200000 || plan.IncludedMembers != 20 || plan.PricePerMember != 12000 {
		t.Fatalf("valores guardados inesperados: %+v", plan)
	}
	if plan.AnnualDiscountPercent != 10 || plan.ProtectionMonths != 12 || plan.Currency != models.PlanCurrencyPYG {
		t.Fatalf("condiciones guardadas inesperadas: %+v", plan)
	}
	if plan.CreatedBy == nil || *plan.CreatedBy != admin.ID {
		t.Fatal("la tarifa debe registrar su autor")
	}
	if plan.Notes == nil || *plan.Notes != "Ajuste de lanzamiento" {
		t.Fatal("la tarifa debe conservar el motivo")
	}
}

func TestNewGlobalRateEndsThePreviousVersion(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	acting := client.ActingAs(&admin)

	acting.Post("/admin/pricing", pricingPlanValues(150000, 15, 10000, "2026-12-01")).AssertRedirect("/admin/subscriptions")
	acting.Post("/admin/pricing", pricingPlanValues(180000, 15, 10000, "2027-01-01")).AssertRedirect("/admin/subscriptions")

	plans, err := model.Query[models.PricingPlan]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 {
		t.Fatalf("tarifas = %d, se esperaba 2", len(plans))
	}
	if plans[0].EndsAt == nil {
		t.Fatal("la versión anterior debe quedar finalizada")
	}
	if !plans[0].EndsAt.Equal(*plans[1].StartsAt) {
		t.Fatalf("la versión anterior debe terminar cuando rige la nueva: %v", plans[0].EndsAt)
	}
	if plans[1].EndsAt != nil {
		t.Fatal("la versión nueva debe quedar vigente")
	}
}

func TestPricingFormRejectsLongNotesAndInvalidRanges(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	acting := client.ActingAs(&admin)

	values := pricingPlanValues(150000, 15, 10000, "2026-12-01")
	values.Set("notes", strings.Repeat("a", 501))
	acting.Post("/admin/pricing", values).AssertInvalid("notes")

	values = pricingPlanValues(150000, 15, 10000, "2026-12-01")
	values.Set("annual_discount_percent", "5")
	acting.Post("/admin/pricing", values).AssertInvalid("annual_discount_percent")

	values = pricingPlanValues(150000, 15, 10000, "2026-12-01")
	values.Set("protection_months", "6")
	acting.Post("/admin/pricing", values).AssertInvalid("protection_months")

	values = pricingPlanValues(0, 15, 10000, "2026-12-01")
	acting.Post("/admin/pricing", values).AssertInvalid("minimum_fee")
}

func TestSubscriptionsIndexListsConditionsAndPlans(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	pricingBase(t, client, 5)

	client.ActingAs(&admin).Get("/admin/subscriptions").
		AssertOK().
		AssertInertia("Admin/Subscriptions/Index")
}

func TestGlobalTermsFallBackToTheInitialConfiguration(t *testing.T) {
	client := tests.New(t)
	terms, err := billing.ResolveOrganization(client.Context(), 0, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if terms.MinimumFee != billing.InitialMinimumFee || terms.IncludedMembers != billing.InitialIncludedMembers {
		t.Fatalf("configuración inicial inesperada: %+v", terms)
	}
}
