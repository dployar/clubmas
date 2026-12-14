package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOverlappingVersionsAreRejected(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	acting := client.ActingAs(&admin)

	acting.Post("/admin/pricing", pricingPlanValues(150000, 15, 10000, "2026-12-01")).AssertRedirect("/admin/subscriptions")

	// Una versión que empezaría antes que la vigente se solapa.
	acting.Post("/admin/pricing", pricingPlanValues(160000, 15, 10000, "2026-11-15")).AssertStatus(409)

	count, err := model.Query[models.PricingPlan]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("tarifas = %d, se esperaba 1", count)
	}
}

func TestEndedVersionsCannotBeEdited(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	pricingCreatePlan(t, client, models.PricingPlan{
		MinimumFee:            150000,
		IncludedMembers:       15,
		PricePerMember:        10000,
		AnnualDiscountPercent: 10,
		ProtectionMonths:      12,
		Currency:              models.PlanCurrencyPYG,
	})

	plan, err := model.Query[models.PricingPlan]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/admin/pricing/"+itoa(plan.ID)+"/end", nil).AssertRedirect("/admin/subscriptions")

	fresh, err := model.Query[models.PricingPlan]().Find(client.Context(), plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.EndsAt == nil {
		t.Fatal("la versión finalizada debe conservar su fecha de fin")
	}

	// Finalizar dos veces no está permitido.
	client.ActingAs(&admin).Post("/admin/pricing/"+itoa(plan.ID)+"/end", nil).AssertStatus(409)
}

func TestVersionsOfDifferentScopesDoNotOverlap(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	organization, _ := pricingOrganization(t, client, 2)

	acting := client.ActingAs(&admin)
	acting.Post("/admin/pricing", pricingPlanValues(150000, 15, 10000, "2026-12-01")).AssertRedirect("/admin/subscriptions")

	values := pricingPlanValues(300000, 15, 12000, "2026-12-01")
	acting.Post("/admin/subscriptions/"+itoa(organization.ID)+"/pricing", values).AssertRedirect("/admin/subscriptions")

	count, err := model.Query[models.PricingPlan]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("tarifas = %d, se esperaban 2 alcances distintos", count)
	}
}
