package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestConversionRecordsWhoAcceptedAndWithWhichConditions(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	organization, _ := pricingOrganization(t, client, 4)

	trialEnd := time.Now().AddDate(0, 0, 5)
	subscription := models.Subscription{
		OrganizationID: organization.ID,
		Status:         models.SubscriptionTrialing,
		TrialEndsAt:    &trialEnd,
		CutoffDay:      1,
	}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}

	representative := recordSubscriptionContractFixture(t, client, organization, admin)
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/subscriptions/%d/accept", organization.ID), nil).
		AssertRedirect("/admin/subscriptions")

	fresh, err := model.Query[models.Subscription]().Find(client.Context(), subscription.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.SubscriptionActive {
		t.Fatalf("estado = %q, se esperaba active", fresh.Status)
	}
	if fresh.AcceptedBy == nil || *fresh.AcceptedBy != representative.ID {
		t.Fatal("la conversión debe registrar al autor de la aceptación")
	}
	if fresh.CommercialAcceptanceAt == nil {
		t.Fatal("la conversión debe registrar la fecha de aceptación")
	}
	if fresh.TermsSnapshot == nil {
		t.Fatal("la conversión debe guardar las condiciones aceptadas")
	}

	snapshot := *fresh.TermsSnapshot
	if snapshot["minimum_fee"] != float64(150000) && snapshot["minimum_fee"] != int64(150000) && snapshot["minimum_fee"] != 150000 {
		t.Fatalf("las condiciones aceptadas no incluyen el mínimo: %+v", snapshot)
	}
}

func TestAcceptanceIsRejectedForAPendingSubscription(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	organization, _ := pricingOrganization(t, client, 2)

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/subscriptions/%d/accept", organization.ID), nil).
		AssertStatus(409)
}
