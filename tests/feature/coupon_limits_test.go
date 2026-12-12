package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestDailyLimitBlocksSecondRedemption(t *testing.T) {
	client := tests.New(t)
	_, _, merchant, benefit, branch, first := redemptionFixture(t, client)

	daily := 1
	if err := model.Update(client.Context(), &benefit, map[string]any{"max_redemptions_per_day": daily}); err != nil {
		t.Fatal(err)
	}

	operator := createMerchantOperator(t, client, merchant, "merchant_operator")

	client.ActingAs(&operator).Post("/merchant/coupons/redeem", url.Values{
		"coupon_id": {first.ID.String()},
		"branch_id": {fmt.Sprint(branch.ID)},
	}).AssertOK()

	second := createCoupon(t, client, models.OrganizationMembership{ID: first.OrganizationMembershipID}, benefit, "WXYZ-ABCD-EFGH-JKLM", models.CouponGenerated, time.Now(), time.Now().Add(time.Hour))

	client.ActingAs(&operator).Post("/merchant/coupons/redeem", url.Values{
		"coupon_id": {second.ID.String()},
		"branch_id": {fmt.Sprint(branch.ID)},
	}).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Scope("result", func(result *webtest.JSON) {
			result.Equals("valid", false).Equals("reason", "daily_limit").Etc()
		})
		props.Etc()
	})

	count, err := model.Query[models.Redemption]().WhereEq("coupon_id", second.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("el segundo cupón no debería canjearse, canjes = %d", count)
	}
}

func TestRedemptionRecordsAmountChargedAndAudit(t *testing.T) {
	client := tests.New(t)
	_, _, merchant, _, branch, coupon := redemptionFixture(t, client)
	operator := createMerchantOperator(t, client, merchant, "merchant_operator")

	client.ActingAs(&operator).Post("/merchant/coupons/redeem", url.Values{
		"coupon_id": {coupon.ID.String()},
		"branch_id": {fmt.Sprint(branch.ID)},
	}).AssertOK()

	redemption, err := model.Query[models.Redemption]().WhereEq("coupon_id", coupon.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if redemption.RedeemedBy != operator.ID || redemption.MerchantBranchID != branch.ID {
		t.Fatal("el canje debe registrar operador y sucursal")
	}
	if redemption.AmountCharged < 0 || redemption.AmountSaved < 0 {
		t.Fatal("los montos no pueden ser negativos")
	}

	audit, err := model.Query[models.AuditLog]().
		WhereEq("action", "coupon.redeemed").
		First(client.Context())
	if err != nil {
		t.Fatalf("se esperaba registro de auditoría: %v", err)
	}
	if audit.UserID == nil || *audit.UserID != operator.ID {
		t.Fatal("la auditoría debe indicar el operador")
	}
}
