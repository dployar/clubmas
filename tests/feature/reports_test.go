package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/services/billing"
	"app/services/reports"
	"app/tests"
)

func TestOrganizationReportsFilterByPeriodAndIsolateData(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := date.Now(ctx)
	from := now.AddDate(0, 0, -30)
	to := now.Add(time.Hour)

	user := client.Create(factories.User)
	membership := giveActiveMembership(t, client, user)

	otherUser := client.Create(factories.User)
	otherMembership := giveActiveMembership(t, client, otherUser)

	merchant := createMerchant(t, client, "Comercio informes", models.MerchantActive)
	category := createCategory(t, client, "Categoría informes")
	benefit := createBenefit(t, client, merchant, category, "Beneficio informe", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))
	branch := createBranch(t, client, merchant, "Asunción")
	linkBranch(t, client, benefit.ID, branch.ID)

	insideOne := createCoupon(t, client, membership, benefit, code(), models.CouponUsed, now, now.Add(48*time.Hour))
	insideTwo := createCoupon(t, client, membership, benefit, code(), models.CouponUsed, now, now.Add(48*time.Hour))
	outside := createCoupon(t, client, membership, benefit, code(), models.CouponUsed, now.AddDate(0, 0, -60), now.AddDate(0, 0, -59))
	other := createCoupon(t, client, otherMembership, benefit, code(), models.CouponUsed, now, now.Add(48*time.Hour))

	redeem(t, client, insideOne, branch, user, now, 5000)
	redeem(t, client, insideTwo, branch, user, now.Add(-time.Hour), 7000)
	redeem(t, client, outside, branch, user, now.AddDate(0, 0, -60), 9000)
	redeem(t, client, other, branch, otherUser, now, 11000)

	report, err := reports.Organization(ctx, membership.OrganizationID, from, to)
	if err != nil {
		t.Fatal(err)
	}

	if report.Savings != 12000 {
		t.Fatalf("ahorro = %d, se esperaba 12000", report.Savings)
	}
	if report.CouponsUsed != 2 {
		t.Fatalf("canjes = %d, se esperaban 2", report.CouponsUsed)
	}
	if report.MembersWithUsage != 1 {
		t.Fatalf("miembros con uso = %d, se esperaba 1", report.MembersWithUsage)
	}
	if len(report.TopCategories) != 1 || report.TopCategories[0].Name != category.Name {
		t.Fatalf("categorías inesperadas: %+v", report.TopCategories)
	}
}

func TestPlatformMetrics(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	membership := giveActiveMembership(t, client, user)

	other := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa prueba",
		LegalName:       "Empresa Prueba SA",
		TaxID:           "800-111111-1",
		ContactName:     "Admin",
		Email:           "prueba@example.com",
		Phone:           "0981000000",
		Status:          models.OrganizationActive,
		EnrollmentToken: "token-prueba",
	}
	if err := model.Create(ctx, &other); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Subscription{OrganizationID: other.ID, Status: models.SubscriptionTrialing, CutoffDay: 1}); err != nil {
		t.Fatal(err)
	}

	cancelled := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa cancelada",
		LegalName:       "Empresa Cancelada SA",
		TaxID:           "800-222222-2",
		ContactName:     "Admin",
		Email:           "cancelada@example.com",
		Phone:           "0981000000",
		Status:          models.OrganizationActive,
		EnrollmentToken: "token-cancelada",
	}
	if err := model.Create(ctx, &cancelled); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Subscription{OrganizationID: cancelled.ID, Status: models.SubscriptionCancelled, CutoffDay: 1}); err != nil {
		t.Fatal(err)
	}

	merchant := createMerchant(t, client, "Comercio métricas", models.MerchantActive)
	category := createCategory(t, client, "Métricas")
	now := date.Now(ctx)
	benefit := createBenefit(t, client, merchant, category, "Beneficio métricas", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))
	createCoupon(t, client, membership, benefit, code(), models.CouponGenerated, now, now.Add(48*time.Hour))

	metrics, err := reports.Platform(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if metrics.PayingOrganizations != 1 {
		t.Fatalf("empresas de pago = %d, se esperaba 1", metrics.PayingOrganizations)
	}
	if metrics.TrialingOrganizations != 1 {
		t.Fatalf("empresas en prueba = %d, se esperaba 1", metrics.TrialingOrganizations)
	}
	if metrics.OrganizationCancellations != 1 {
		t.Fatalf("cancelaciones = %d, se esperaba 1", metrics.OrganizationCancellations)
	}
	if metrics.ActiveMerchants != 1 {
		t.Fatalf("comercios activos = %d, se esperaba 1", metrics.ActiveMerchants)
	}
	if metrics.CouponsGenerated != 1 {
		t.Fatalf("cupones generados = %d, se esperaba 1", metrics.CouponsGenerated)
	}
	// Con una sola membresía activa se aplica el mínimo mensual de la tarifa inicial.
	if metrics.MonthlyRecurringRevenue != billing.InitialMinimumFee {
		t.Fatalf("MRR = %d, se esperaba %d", metrics.MonthlyRecurringRevenue, billing.InitialMinimumFee)
	}
}

func redeem(t *testing.T, client *laraveltest.Client, coupon models.Coupon, branch models.MerchantBranch, operator models.User, at time.Time, saved int64) {
	t.Helper()

	if _, err := db.Table("coupons").WhereEq("id", coupon.ID).Update(client.Context(), db.Values{"status": models.CouponUsed}); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(client.Context(), &models.Redemption{
		CouponID:         coupon.ID,
		MerchantBranchID: branch.ID,
		RedeemedBy:       operator.ID,
		RedeemedAt:       at,
		AmountSaved:      saved,
	}); err != nil {
		t.Fatal(err)
	}
}

func code() string {
	return str.Random(16)
}
