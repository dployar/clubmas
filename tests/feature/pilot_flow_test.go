package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/billing"
	"app/tests"
)

// TestPilotEndToEndFlow recorre habilitación → canje → aceptación → primer
// cierre pago → registro de transferencia.
func TestPilotEndToEndFlow(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	beneficiary := client.Create(factories.User)
	operator := client.Create(factories.User)

	organization, program := pilotOrganization(t, client)
	pilotMembership(t, client, organization.ID, program.ID, beneficiary.Email, models.MembershipActive, &beneficiary.ID)

	// 1. Habilitación de la prueba desde el panel.
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/subscriptions/%d/trial", organization.ID), nil).
		AssertRedirect("/admin/subscriptions")

	// 2. Canje del empleado.
	now := time.Now()
	merchant := createMerchant(t, client, "Comercio piloto", models.MerchantActive)
	category := createCategory(t, client, "Piloto")
	benefit := createBenefit(t, client, merchant, category, "Beneficio piloto", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))
	branch := createBranch(t, client, merchant, "Asunción")
	linkBranch(t, client, benefit.ID, branch.ID)

	client.ActingAs(&beneficiary).
		Post(fmt.Sprintf("/app/benefits/%d/claim", benefit.ID), nil).
		AssertRedirectContains("/app/coupons/")

	coupon, err := model.Query[models.Coupon]().WhereEq("benefit_id", benefit.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	code := coupon.Code()

	role := roleNamed(t, client, "merchant_operator")
	merchantID := merchant.ID
	if err := model.Create(client.Context(), &models.UserRole{
		UserID:     operator.ID,
		RoleID:     role.ID,
		MerchantID: &merchantID,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&operator).
		Post("/merchant/coupons/redeem", url.Values{
			"code":      {code},
			"branch_id": {fmt.Sprint(branch.ID)},
		}).AssertOK()

	redemptions, err := model.Query[models.Redemption]().WhereEq("coupon_id", coupon.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if redemptions != 1 {
		t.Fatalf("canjes = %d, se esperaba 1", redemptions)
	}

	// 3. Aceptación comercial.
	recordSubscriptionContractFixture(t, client, organization, admin)
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/subscriptions/%d/accept", organization.ID), nil).
		AssertRedirect("/admin/subscriptions")

	subscription, err := model.Query[models.Subscription]().WhereEq("organization_id", organization.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if subscription.BillingStartsOn == nil {
		t.Fatal("la aceptación debe fijar el primer período pago")
	}

	// 4. Primer cierre pago.
	start := *subscription.BillingStartsOn
	period := models.BillingPeriod{
		SubscriptionID: subscription.ID,
		StartsOn:       start,
		EndsOn:         start.AddDate(0, 1, -1),
		Status:         models.BillingPeriodOpen,
	}
	if err := model.Create(client.Context(), &period); err != nil {
		t.Fatal(err)
	}

	record, err := billing.ClosePeriod(client.Context(), period.ID, start.AddDate(0, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if record == nil || record.Status != models.BillingRecordIssued {
		t.Fatalf("se esperaba un registro emitido: %+v", record)
	}
	if record.Amount != billing.InitialMinimumFee {
		t.Fatalf("importe = %d, se esperaba el mínimo de %d", record.Amount, billing.InitialMinimumFee)
	}

	// 5. Registro de la transferencia.
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/billing/%d/payments", record.ID), url.Values{
			"amount":    {fmt.Sprint(record.Amount)},
			"paid_on":   {"2026-12-20"},
			"method":    {models.PaymentTransfer},
			"reference": {"TRF-PILOTO-001"},
		}).AssertRedirect("/admin/billing")

	loaded, err := model.Query[models.BillingRecord]().WhereEq("id", record.ID).With("payments").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.PaymentStatus() != models.BillingStatusPaid {
		t.Fatalf("estado de pago = %q, se esperaba paid", loaded.PaymentStatus())
	}

	client.ActingAs(&admin).Get("/admin/billing").AssertOK().AssertInertia("Admin/Billing/Index")
}
