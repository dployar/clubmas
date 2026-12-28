package unit_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/billing"
	"app/tests"
)

func TestAnnualSubscriptionOpensASingleTwelveMonthPeriod(t *testing.T) {
	client := tests.New(t)
	organization, program, subscription := billingBase(t, client)

	if err := model.Update(client.Context(), &subscription, db.Values{"billing_interval": models.BillingIntervalAnnual}); err != nil {
		t.Fatal(err)
	}
	subscription.BillingInterval = models.BillingIntervalAnnual

	for i := range 20 {
		pilotMembershipForBilling(t, client, organization.ID, program.ID, fmt.Sprintf("anual-%d@example.com", i), models.MembershipActive)
	}

	at := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)
	period, err := billing.OpenPeriod(client.Context(), &subscription, at)
	if err != nil {
		t.Fatal(err)
	}

	if period.EndsOn.Before(period.StartsOn.AddDate(0, 11, 20)) {
		t.Fatalf("el período anual debe abarcar doce meses: %v → %v", period.StartsOn, period.EndsOn)
	}

	// Sin pago anticipado no hay descuento.
	unpaid, err := billing.ClosePeriod(client.Context(), period.ID, at.AddDate(0, 12, 0))
	if err != nil {
		t.Fatal(err)
	}
	if unpaid.Amount != 2400000 || unpaid.NetAmount != 2400000 {
		t.Fatalf("importe anual sin pago = %d (neto %d), se esperaba 2400000", unpaid.Amount, unpaid.NetAmount)
	}
}

func TestAnnualDiscountAppliesOnlyWithTheFullPaymentRegistered(t *testing.T) {
	client := tests.New(t)
	_, _, subscription := billingBase(t, client)

	prepaid := time.Date(2026, time.November, 20, 0, 0, 0, 0, time.UTC)
	if err := model.Update(client.Context(), &subscription, db.Values{
		"billing_interval":  models.BillingIntervalAnnual,
		"annual_prepaid_at": prepaid,
	}); err != nil {
		t.Fatal(err)
	}

	loadSubscription := func() models.Subscription {
		fresh, err := model.Query[models.Subscription]().Find(client.Context(), subscription.ID)
		if err != nil {
			t.Fatal(err)
		}
		return fresh
	}

	at := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)
	fresh := loadSubscription()
	period, err := billing.OpenPeriod(client.Context(), &fresh, at)
	if err != nil {
		t.Fatal(err)
	}

	record, err := billing.ClosePeriod(client.Context(), period.ID, at.AddDate(0, 12, 0))
	if err != nil {
		t.Fatal(err)
	}
	if record.Amount != 1620000 || record.DiscountAmount != 180000 || record.NetAmount != 1620000 {
		t.Fatalf("importe anual con pago = %d (descuento %d, neto %d), se esperaba 1620000", record.Amount, record.DiscountAmount, record.NetAmount)
	}
}
