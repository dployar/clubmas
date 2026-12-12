package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestCouponsListPaginatesTwentyPerPage(t *testing.T) {
	client := tests.New(t)
	user, membership, _, benefit, _, _ := redemptionFixture(t, client)

	for i := 0; i < 23; i++ {
		code := fmt.Sprintf("AAAA-BBBB-CCCC-%04d", i)
		coupon := createCoupon(t, client, membership, benefit, code, models.CouponGenerated, time.Now(), time.Now().Add(time.Hour))
		_ = coupon
	}

	client.ActingAs(&user).Get("/app/coupons").
		AssertInertia("Beneficiary/Coupons/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("coupons", 20)
			props.Equals("per_page", 20)
			props.Etc()
		})
}

func TestBenefitsCatalogPaginatesTwentyPerPage(t *testing.T) {
	client := tests.New(t)
	user, _, merchant, _, _, _ := redemptionFixture(t, client)

	category := createCategory(t, client, "Catálogo")
	now := time.Now()
	for i := 0; i < 4; i++ {
		createBenefit(t, client, merchant, category, fmt.Sprintf("Beneficio %d", i), models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))
	}

	client.ActingAs(&user).Get("/app/benefits").
		AssertInertia("Beneficiary/Benefits/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("per_page", 20)
			props.Etc()
		})
}
