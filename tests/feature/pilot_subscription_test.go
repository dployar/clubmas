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

func TestAcceptCommercialStoresPriceAndFirstBillingPeriod(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	user := client.Create(factories.User)

	organization, program := pilotOrganization(t, client)
	_ = program

	future := time.Now().In(time.Local).AddDate(0, 0, 10)
	subscription := models.Subscription{
		OrganizationID: organization.ID,
		Status:         models.SubscriptionTrialing,
		TrialEndsAt:    &future,
		CutoffDay:      1,
	}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}
	pilotMembership(t, client, organization.ID, program.ID, user.Email, models.MembershipActive, &user.ID)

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
		t.Fatal("la aceptación debe conservar quién la registró")
	}
	if fresh.CommercialAcceptanceAt == nil {
		t.Fatal("la aceptación debe conservar cuándo se registró")
	}
	if fresh.AcceptedPricePerMember == nil || *fresh.AcceptedPricePerMember != billing.InitialPricePerMember {
		t.Fatalf("tarifa acordada = %v, se esperaba %d", fresh.AcceptedPricePerMember, billing.InitialPricePerMember)
	}
	if fresh.BillingStartsOn == nil {
		t.Fatal("la aceptación debe fijar el primer período pago")
	}
	if fresh.ContractStartedOn == nil || fresh.ContractStartedOn.Before(future.Add(-time.Minute)) {
		t.Fatalf("el contrato no puede iniciar antes del fin de la prueba: %v / %v", fresh.ContractStartedOn, future)
	}
	if fresh.ContractStartedOn == nil || fresh.ContractStartedOn.Format("2006-01-02") != fresh.BillingStartsOn.Format("2006-01-02") {
		t.Fatalf("el contrato debe iniciar en el primer período pago: %v / %v", fresh.ContractStartedOn, fresh.BillingStartsOn)
	}
	if fresh.ContractEndsOn == nil || !fresh.ContractEndsOn.After(*fresh.BillingStartsOn) {
		t.Fatalf("el contrato debe tener fin posterior al inicio: %v", fresh.ContractEndsOn)
	}
	if fresh.BillingAnchor != models.AnchorContractAnniv {
		t.Fatalf("el anclaje debe ser aniversario de contratación, fue %q", fresh.BillingAnchor)
	}
}

func TestLateAcceptanceStartsNextCutoffWithoutRetroactiveBilling(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	organization, _ := pilotOrganization(t, client)
	past := time.Now().AddDate(0, 0, -5)
	subscription := models.Subscription{
		OrganizationID: organization.ID,
		Status:         models.SubscriptionTrialing,
		TrialEndsAt:    &past,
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

	if fresh.BillingStartsOn == nil || !fresh.BillingStartsOn.After(time.Now().AddDate(0, 0, -1)) {
		t.Fatalf("la aceptación tardía debe iniciar el cobro en la fecha efectiva, fue %v", fresh.BillingStartsOn)
	}
}

func TestPeriodBeforeFirstBillingStartIsNotCharged(t *testing.T) {
	client := tests.New(t)
	organization, _ := pilotOrganization(t, client)
	subscription := pilotSubscription(t, client, organization.ID)

	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	nextMonth := start.AddDate(0, 1, 0)

	if err := model.Update(client.Context(), &subscription, db.Values{
		"billing_starts_on": nextMonth,
	}); err != nil {
		t.Fatal(err)
	}

	period := models.BillingPeriod{
		SubscriptionID: subscription.ID,
		StartsOn:       start,
		EndsOn:         nextMonth.AddDate(0, 0, -1),
		Status:         models.BillingPeriodOpen,
	}
	if err := model.Create(client.Context(), &period); err != nil {
		t.Fatal(err)
	}

	record, err := billing.ClosePeriod(client.Context(), period.ID, nextMonth.AddDate(0, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if record != nil {
		t.Fatalf("no debe facturarse un período anterior al primer período pago: %+v", record)
	}

	count, err := model.Query[models.BillingRecord]().WhereEq("billing_period_id", period.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("registros = %d, se esperaban 0", count)
	}
}

func TestExpiredTrialKeepsIssuedCouponsAccessible(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	_, _, subscription, _ := pilotBase(t, client, user)

	now := time.Now()
	merchant := createMerchant(t, client, "Comercio cupón vigente", models.MerchantActive)
	category := createCategory(t, client, "Cupón vigente")
	benefit := createBenefit(t, client, merchant, category, "Beneficio vigente", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))
	membership, err := model.Query[models.OrganizationMembership]().WhereEq("email", user.Email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	coupon := createCoupon(t, client, membership, benefit, "ABCD-EFGH-JKLM-NPQR", models.CouponGenerated, now.Add(-time.Hour), now.Add(24*time.Hour))

	past := now.Add(-time.Hour)
	if err := model.Update(client.Context(), &subscription, db.Values{
		"status":        models.SubscriptionTrialing,
		"trial_ends_at": past,
	}); err != nil {
		t.Fatal(err)
	}

	beneficiary := client.ActingAs(&user)
	beneficiary.Get("/app/coupons").AssertOK()
	beneficiary.Get("/app/coupons/" + coupon.ID.String()).AssertOK()
	beneficiary.Get("/app/benefits").AssertForbidden()
}
