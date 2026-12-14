package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOnlySuperadminsCanChangeRates(t *testing.T) {
	client := tests.New(t)
	organization, _ := pricingOrganization(t, client, 3)
	organizationAdmin := createOrganizationAdmin(t, client, organization)

	values := pricingPlanValues(150000, 15, 10000, "2026-12-01")
	client.ActingAs(&organizationAdmin).
		Post("/admin/pricing", values).
		AssertStatus(403)

	count, err := model.Query[models.PricingPlan]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("se crearon %d tarifas sin autorización", count)
	}
}

func TestManipulatedAmountsCannotAlterTheStoredRate(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	values := pricingPlanValues(150000, 15, 10000, "2026-12-01")
	values.Set("amount", "1")
	values.Set("total", "1")

	client.ActingAs(&admin).Post("/admin/pricing", values).AssertRedirect("/admin/subscriptions")

	plan, err := model.Query[models.PricingPlan]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if plan.MinimumFee != 150000 || plan.PricePerMember != 10000 {
		t.Fatalf("la tarifa guardada no coincide con el formulario: %+v", plan)
	}
}

func TestOrganizationRateRequiresASuperadminToo(t *testing.T) {
	client := tests.New(t)
	organization, _ := pricingOrganization(t, client, 3)
	organizationAdmin := createOrganizationAdmin(t, client, organization)

	values := pricingPlanValues(300000, 15, 10000, "2026-12-01")
	client.ActingAs(&organizationAdmin).
		Post(fmt.Sprintf("/admin/subscriptions/%d/pricing", organization.ID), values).
		AssertStatus(403)
}

func TestPricingEndRejectsUnknownPlans(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	client.ActingAs(&admin).
		Post("/admin/pricing/999/end", url.Values{}).
		AssertStatus(404)
}
