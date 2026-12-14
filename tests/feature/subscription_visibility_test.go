package feature_test

import (
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestOrganizationSeesOnlyItsOwnConditions(t *testing.T) {
	client := tests.New(t)

	first, _, _ := pricingBase(t, client, 5)
	second, _, _ := pricingBase(t, client, 5)

	firstAdmin := createOrganizationAdmin(t, client, first)
	secondAdmin := createOrganizationAdmin(t, client, second)

	firstID := first.ID
	if err := model.Create(client.Context(), &models.PricingPlan{
		OrganizationID:        &firstID,
		MinimumFee:            300000,
		IncludedMembers:       15,
		PricePerMember:        10000,
		AnnualDiscountPercent: 10,
		ProtectionMonths:      12,
		Currency:              models.PlanCurrencyPYG,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&firstAdmin).Get("/organization/subscription").
		AssertOK().
		AssertInertia("Organization/Subscription").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("terms", func(terms *webtest.JSON) {
				terms.Equals("minimum_fee", 300000).Etc()
			})
			props.Scope("organization", func(organization *webtest.JSON) {
				organization.Equals("id", firstID).Etc()
			})
			props.Etc()
		})

	client.ActingAs(&secondAdmin).Get("/organization/subscription").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("terms", func(terms *webtest.JSON) {
				terms.Equals("minimum_fee", 150000).Etc()
			})
			props.Scope("organization", func(organization *webtest.JSON) {
				organization.Equals("id", second.ID).Etc()
			})
			props.Etc()
		})
}

func TestOrganizationAdminCannotChangeConditions(t *testing.T) {
	client := tests.New(t)
	organization, _ := pricingOrganization(t, client, 3)
	admin := createOrganizationAdmin(t, client, organization)

	client.ActingAs(&admin).
		Post("/admin/pricing", pricingPlanValues(1, 1, 1, "2026-12-01")).
		AssertStatus(403)
}

func TestOrganizationWithoutSubscriptionSeesEmptyState(t *testing.T) {
	client := tests.New(t)
	organization, _ := pricingOrganization(t, client, 2)
	admin := createOrganizationAdmin(t, client, organization)

	client.ActingAs(&admin).Get("/organization/subscription").AssertOK()
}
