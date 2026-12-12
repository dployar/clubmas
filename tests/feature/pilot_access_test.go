package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/access"
	"app/tests"
)

func TestAccessServicePicksEnabledMembership(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	expiredOrganization, expiredProgram := pilotOrganization(t, client)
	past := time.Now().Add(-time.Hour)
	if err := model.Create(client.Context(), &models.Subscription{
		OrganizationID: expiredOrganization.ID,
		Status:         models.SubscriptionTrialing,
		TrialEndsAt:    &past,
		CutoffDay:      1,
	}); err != nil {
		t.Fatal(err)
	}
	pilotMembership(t, client, expiredOrganization.ID, expiredProgram.ID, user.Email, models.MembershipActive, &user.ID)

	enabled, err := access.AnyEnabledMembership(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if enabled {
		t.Fatal("una prueba vencida no debe habilitar el acceso")
	}

	enabledOrganization, enabledProgram := pilotOrganization(t, client)
	pilotSubscription(t, client, enabledOrganization.ID)
	pilotMembership(t, client, enabledOrganization.ID, enabledProgram.ID, user.Email, models.MembershipActive, &user.ID)

	membership, err := access.EnabledMembership(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if membership == nil || membership.OrganizationID != enabledOrganization.ID {
		t.Fatal("debe elegirse la membresía de la institución habilitada")
	}
}

func TestBeneficiaryPortalRequiresEnabledSubscription(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	organization, program, subscription, membership := pilotBase(t, client, user)
	_ = program

	beneficiary := client.ActingAs(&user)
	for _, path := range []string{"/app", "/app/benefits", "/app/favorites"} {
		beneficiary.Get(path).AssertOK()
	}
	beneficiary.Get("/app/profile").AssertOK()
	beneficiary.Get("/app/coupons").AssertOK()

	past := time.Now().Add(-time.Hour)
	if err := model.Update(client.Context(), &subscription, db.Values{
		"status":        models.SubscriptionTrialing,
		"trial_ends_at": past,
	}); err != nil {
		t.Fatal(err)
	}
	_ = organization

	beneficiary.Get("/app").AssertForbidden().AssertInertia("Beneficiary/Suspended")
	for _, path := range []string{"/app/benefits", "/app/favorites"} {
		beneficiary.Get(path).AssertForbidden()
	}
	beneficiary.Get("/app/profile").AssertOK()
	beneficiary.Get("/app/coupons").AssertOK()

	now := time.Now()
	merchant := createMerchant(t, client, "Comercio bloqueado", models.MerchantActive)
	category := createCategory(t, client, "Bloqueo")
	benefit := createBenefit(t, client, merchant, category, "Beneficio bloqueado", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

	beneficiary.Post(fmt.Sprintf("/app/benefits/%d/claim", benefit.ID), nil).AssertForbidden()

	count, err := model.Query[models.Coupon]().WhereEq("benefit_id", benefit.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("cupones emitidos = %d, se esperaba 0", count)
	}
	_ = membership
}

func TestOperatorCanRedeemButNotManageBenefits(t *testing.T) {
	client := tests.New(t)
	merchant := createMerchant(t, client, "Comercio roles", models.MerchantActive)
	operator := createMerchantOperator(t, client, merchant, "merchant_operator")

	acting := client.ActingAs(&operator)
	acting.Get("/merchant").AssertOK()
	acting.Get("/merchant/coupons").AssertOK()

	acting.Post("/merchant/coupons/validate", url.Values{
		"code":      {"ABCD-EFGH-JKLM-NPQR"},
		"branch_id": {"1"},
	}).AssertOK()

	acting.Get("/merchant/benefits").AssertForbidden()
	acting.Get("/merchant/branches").AssertForbidden()
	acting.Get("/merchant/profile").AssertForbidden()

	admin := createMerchantOperator(t, client, merchant, "merchant_admin")
	adminClient := client.ActingAs(&admin)
	adminClient.Get("/merchant/benefits").AssertOK()
	adminClient.Get("/merchant/branches").AssertOK()
	adminClient.Get("/merchant/profile").AssertOK()
}

func TestMerchantDashboardExposesRoleCapabilities(t *testing.T) {
	client := tests.New(t)
	merchant := createMerchant(t, client, "Comercio menú", models.MerchantActive)
	operator := createMerchantOperator(t, client, merchant, "merchant_operator")

	client.ActingAs(&operator).Get("/merchant").
		AssertOK().
		AssertInertia("Merchant/Dashboard").
		AssertProp("capabilities.can_redeem_coupons", true).
		AssertProp("capabilities.can_manage_benefits", false)

	admin := createMerchantOperator(t, client, merchant, "merchant_admin")
	client.ActingAs(&admin).Get("/merchant").
		AssertOK().
		AssertProp("capabilities.can_manage_benefits", true)
}
