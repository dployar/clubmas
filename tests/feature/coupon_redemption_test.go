package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/services/coupons"
	"app/tests"
)

// redemptionFixture arma un cupón vigente con su comercio, beneficio y sucursal.
func redemptionFixture(t *testing.T, client *laraveltest.Client) (models.User, models.OrganizationMembership, models.Merchant, models.Benefit, models.MerchantBranch, models.Coupon) {
	t.Helper()

	user, membership, merchant, benefit, branch := redemptionBase(t, client)
	coupon := createCoupon(t, client, membership, benefit, "ABCD-EFGH-JKLM-NPQR", models.CouponGenerated, time.Now(), time.Now().Add(48*time.Hour))

	return user, membership, merchant, benefit, branch, coupon
}

func TestMerchantOpensCouponFromQRWithEmployeeData(t *testing.T) {
	client := tests.New(t)
	user, membership, merchant, benefit, _, coupon := redemptionFixture(t, client)

	phone := "+595981123456"
	if err := model.Update(client.Context(), &user, map[string]any{"phone": phone}); err != nil {
		t.Fatal(err)
	}

	operator := createMerchantOperator(t, client, merchant, "merchant_operator")
	giveActiveMembership(t, client, operator)

	client.ActingAs(&operator).Get("/merchant/coupons/" + coupon.ID.String()).
		AssertOK().
		AssertInertia("Merchant/Coupons/Result").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("result", func(result *webtest.JSON) {
				result.Equals("valid", true).Etc()
				result.Scope("employee", func(employee *webtest.JSON) {
					employee.Equals("name", user.Name).Equals("phone", phone).Etc()
				})
				result.Scope("prices", func(prices *webtest.JSON) {
					prices.Etc()
				})
				result.Etc()
			})
			props.Etc()
		})

	if membership.ID == 0 {
		t.Fatal("la membresía de prueba debería existir")
	}
	_ = benefit
}

func TestMerchantValidatesCouponByManualCode(t *testing.T) {
	client := tests.New(t)
	_, _, merchant, _, branch, coupon := redemptionFixture(t, client)
	operator := createMerchantOperator(t, client, merchant, "merchant_operator")

	client.ActingAs(&operator).Post("/merchant/coupons/validate", url.Values{
		"code":      {coupon.Code()},
		"branch_id": {fmt.Sprint(branch.ID)},
	}).AssertOK().AssertInertia("Merchant/Coupons/Result")
}

func TestCouponFromAnotherMerchantIsDenied(t *testing.T) {
	client := tests.New(t)
	user, _, _, _, _, coupon := redemptionFixture(t, client)

	phone := "+595981999111"
	if err := model.Update(client.Context(), &user, map[string]any{"phone": phone}); err != nil {
		t.Fatal(err)
	}

	otherMerchant := createMerchant(t, client, "Otro comercio", models.MerchantActive)
	operator := createMerchantOperator(t, client, otherMerchant, "merchant_operator")

	res := client.ActingAs(&operator).Get("/merchant/coupons/" + coupon.ID.String())
	res.AssertForbidden()

	for _, leaked := range []string{coupon.Code(), phone, user.Name} {
		if strings.Contains(res.Body, leaked) {
			t.Fatalf("la respuesta denegada no debe incluir datos del empleado (%q)", leaked)
		}
	}
}

func TestCouponQRURLRequiresMerchantSession(t *testing.T) {
	client := tests.New(t)
	_, _, _, _, _, coupon := redemptionFixture(t, client)

	client.Get("/merchant/coupons/" + coupon.ID.String()).AssertRedirect("/login")
}

func TestCouponCannotBeRedeemedTwice(t *testing.T) {
	client := tests.New(t)
	_, _, merchant, _, branch, coupon := redemptionFixture(t, client)
	operator := createMerchantOperator(t, client, merchant, "merchant_operator")

	client.ActingAs(&operator).Post("/merchant/coupons/redeem", url.Values{
		"coupon_id": {coupon.ID.String()},
		"branch_id": {fmt.Sprint(branch.ID)},
	}).AssertOK()

	client.ActingAs(&operator).Post("/merchant/coupons/redeem", url.Values{
		"coupon_id": {coupon.ID.String()},
		"branch_id": {fmt.Sprint(branch.ID)},
	}).AssertOK()

	count, err := model.Query[models.Redemption]().WhereEq("coupon_id", coupon.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("canjes = %d, se esperaba 1", count)
	}

	fresh, err := model.Fresh(client.Context(), &coupon)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.CouponUsed {
		t.Fatalf("estado = %q, se esperaba used", fresh.Status)
	}
}

func TestCouponQRContentIsURLWithoutSecrets(t *testing.T) {
	client := tests.New(t)
	_, _, _, _, _, coupon := redemptionFixture(t, client)

	content, err := coupons.QRURL(client.Context(), coupon.ID.String())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, coupon.ID.String()) {
		t.Fatalf("el QR debe incluir el identificador del cupón: %q", content)
	}
	if strings.Contains(content, coupon.Code()) {
		t.Fatal("el QR no debe contener el código secreto")
	}
}
