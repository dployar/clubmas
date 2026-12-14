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

func TestTrialLastsThirtyDays(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	organization, _ := pricingOrganization(t, client, 2)

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/subscriptions/%d/trial", organization.ID), nil).
		AssertRedirect("/admin/subscriptions")

	subscription, err := model.Query[models.Subscription]().WhereEq("organization_id", organization.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if subscription.Status != models.SubscriptionTrialing || subscription.TrialStartedAt == nil || subscription.TrialEndsAt == nil {
		t.Fatalf("la prueba no quedó registrada: %+v", subscription)
	}

	days := subscription.TrialEndsAt.Sub(*subscription.TrialStartedAt).Hours() / 24
	if int(days+0.5) != 30 {
		t.Fatalf("la prueba dura %.1f días, se esperaban 30", days)
	}
}

func TestExpiredTrialSuspendsTheBenefits(t *testing.T) {
	client := tests.New(t)
	organization, _ := pricingOrganization(t, client, 2)

	past := time.Now().AddDate(0, 0, -1)
	subscription := models.Subscription{
		OrganizationID: organization.ID,
		Status:         models.SubscriptionTrialing,
		TrialEndsAt:    &past,
		CutoffDay:      1,
	}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}

	if err := billing.ExpireTrials(client.Context(), time.Now()); err != nil {
		t.Fatal(err)
	}

	fresh, err := model.Query[models.Subscription]().Find(client.Context(), subscription.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.SubscriptionSuspended {
		t.Fatalf("estado = %q, se esperaba suspended", fresh.Status)
	}
	if fresh.IsEnabled(time.Now()) {
		t.Fatal("una prueba vencida no debe habilitar beneficios")
	}
}
