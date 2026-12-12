package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestCouponVoucherDownloadsAsPDF(t *testing.T) {
	client := tests.New(t)
	user, _, _, _, _, coupon := redemptionFixture(t, client)

	phone := "+595981777333"
	if err := model.Update(client.Context(), &user, map[string]any{"phone": phone}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/app/coupons/" + coupon.ID.String() + "/voucher.pdf").AssertOK()

	res := client.ActingAs(&user).Get("/app/coupons/" + coupon.ID.String() + "/voucher.pdf")
	if !strings.HasPrefix(res.Header.Get("Content-Type"), "application/pdf") {
		t.Fatalf("content-type = %q", res.Header.Get("Content-Type"))
	}
	if !strings.HasPrefix(res.Body, "%PDF") {
		t.Fatal("la respuesta no es un PDF")
	}
	if len(res.Body) < 1000 {
		t.Fatalf("el PDF es demasiado chico: %d bytes", len(res.Body))
	}
	if !strings.Contains(res.Header.Get("Content-Disposition"), "attachment") {
		t.Fatal("el voucher debe descargarse como adjunto")
	}
}

func TestVoucherOfAnotherUserIsDenied(t *testing.T) {
	client := tests.New(t)
	_, _, _, _, _, coupon := redemptionFixture(t, client)

	other := client.Create(factories.User)

	client.ActingAs(&other).Get("/app/coupons/" + coupon.ID.String() + "/voucher.pdf").AssertForbidden()
}

func TestVoucherRouteIsRegistered(t *testing.T) {
	client := tests.New(t)
	user, _, _, _, _, coupon := redemptionFixture(t, client)

	client.ActingAs(&user).Get("/app/coupons/" + coupon.ID.String()).AssertInertia("Beneficiary/Coupons/Show").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Etc()
		})

	client.Get("/app/coupons/" + coupon.ID.String() + "/voucher.pdf").AssertRedirect("/login")
}
