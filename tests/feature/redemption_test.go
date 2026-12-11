package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/coupons"
	"app/tests"
)

func TestOperatorValidatesAndRedeemsCouponOnce(t *testing.T) {
	client := tests.New(t)
	user, membership, merchant, benefit, branch := redemptionBase(t, client)
	operator := createMerchantOperator(t, client, merchant, "merchant_operator")
	coupon := createCoupon(t, client, membership, benefit, "ABCD-EFGH-JKLM-NPQR", models.CouponGenerated, time.Now(), time.Now().Add(48*time.Hour))
	_ = user

	operatorClient := client.ActingAs(&operator)
	operatorClient.Post("/merchant/coupons/validate", url.Values{
		"code":      {coupon.Code()},
		"branch_id": {fmt.Sprint(branch.ID)},
	}).AssertOK().AssertInertia("Merchant/Coupons/Result")

	operatorClient.Post("/merchant/coupons/redeem", url.Values{
		"code":      {coupon.Code()},
		"branch_id": {fmt.Sprint(branch.ID)},
	}).AssertOK().AssertInertia("Merchant/Coupons/Result")

	redeemed, err := model.Fresh(client.Context(), &coupon)
	if err != nil {
		t.Fatal(err)
	}
	if redeemed.Status != models.CouponUsed || redeemed.UsedAt == nil {
		t.Fatalf("estado = %q, se esperaba used con fecha", redeemed.Status)
	}

	redemption, err := model.Query[models.Redemption]().WhereEq("coupon_id", coupon.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if redemption.MerchantBranchID != branch.ID {
		t.Fatalf("sucursal = %d, se esperaba %d", redemption.MerchantBranchID, branch.ID)
	}
	if redemption.RedeemedBy != operator.ID {
		t.Fatalf("operador = %d, se esperaba %d", redemption.RedeemedBy, operator.ID)
	}

	operatorClient.Post("/merchant/coupons/redeem", url.Values{
		"code":      {coupon.Code()},
		"branch_id": {fmt.Sprint(branch.ID)},
	}).AssertOK()

	count, err := model.Query[models.Redemption]().WhereEq("coupon_id", coupon.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("canjes = %d, se esperaba 1", count)
	}
}

func TestNonOperatorCannotValidateCoupons(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/merchant/coupons/validate", url.Values{
		"code":      {"ABCD-EFGH-JKLM-NPQR"},
		"branch_id": {"1"},
	}).AssertForbidden()
}

func redemptionBase(t *testing.T, client *laraveltest.Client) (models.User, models.OrganizationMembership, models.Merchant, models.Benefit, models.MerchantBranch) {
	t.Helper()

	user := client.Create(factories.User)
	membership := giveActiveMembership(t, client, user)

	merchant := createMerchant(t, client, "Comercio canje", models.MerchantActive)
	category := createCategory(t, client, "Canjes")
	now := time.Now()
	benefit := createBenefit(t, client, merchant, category, "Beneficio canjeable", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))
	branch := createBranch(t, client, merchant, "Asunción")
	linkBranch(t, client, benefit.ID, branch.ID)

	return user, membership, merchant, benefit, branch
}

func createMerchantOperator(t *testing.T, client *laraveltest.Client, merchant models.Merchant, roleName string) models.User {
	t.Helper()

	user := client.Create(factories.User)
	role := roleNamed(t, client, roleName)
	merchantID := merchant.ID
	if err := model.Create(client.Context(), &models.UserRole{
		UserID:     user.ID,
		RoleID:     role.ID,
		MerchantID: &merchantID,
	}); err != nil {
		t.Fatal(err)
	}

	return user
}

func roleNamed(t *testing.T, client *laraveltest.Client, name string) models.Role {
	t.Helper()

	role, err := model.Query[models.Role]().WhereEq("name", name).First(client.Context())
	if db.IsNotFound(err) {
		role = models.Role{Name: name, Label: name}
		if err := model.Create(client.Context(), &role); err != nil {
			t.Fatal(err)
		}
		return role
	}
	if err != nil {
		t.Fatal(err)
	}

	return role
}

func createCoupon(t *testing.T, client *laraveltest.Client, membership models.OrganizationMembership, benefit models.Benefit, code, status string, generatedAt, expiresAt time.Time) models.Coupon {
	t.Helper()

	coupon := models.Coupon{
		OrganizationMembershipID: membership.ID,
		BenefitID:                benefit.ID,
		CodeEncrypted:            crypt.NewEncrypted(code),
		CodeHash:                 coupons.Hash(code),
		Status:                   status,
		GeneratedAt:              generatedAt,
		ExpiresAt:                expiresAt,
	}
	if err := model.Create(client.Context(), &coupon); err != nil {
		t.Fatal(err)
	}

	return coupon
}
