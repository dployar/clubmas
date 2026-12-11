package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestExpiredSubscriptionBlocksCouponIssue(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	membership := giveActiveMembership(t, client, user)

	past := date.Now(client.Context()).Add(-time.Hour)
	subscription, err := model.Query[models.Subscription]().WhereEq("organization_id", membership.OrganizationID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &subscription, db.Values{
		"status":        models.SubscriptionTrialing,
		"trial_ends_at": past,
	}); err != nil {
		t.Fatal(err)
	}

	now := date.Now(client.Context())
	merchant := createMerchant(t, client, "Comercio suscripción", models.MerchantActive)
	category := createCategory(t, client, "Suscripción")
	benefit := createBenefit(t, client, merchant, category, "Beneficio bloqueado", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

	client.ActingAs(&user).
		Post(fmt.Sprintf("/app/beneficios/%d/obtener", benefit.ID), nil).
		AssertInvalid("benefit")

	count, err := model.Query[models.Coupon]().WhereEq("benefit_id", benefit.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("cupones = %d, se esperaba 0", count)
	}
}
