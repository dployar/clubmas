package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/coupons"
	"app/tests"
)

func TestIssueCouponCreates48HourExpiry(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	now := date.Now(client.Context())
	merchant := createMerchant(t, client, "Comercio cupón", models.MerchantActive)
	category := createCategory(t, client, "Cupones")
	benefit := createBenefit(t, client, merchant, category, "Beneficio con cupón", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

	client.ActingAs(&user).
		Post(fmt.Sprintf("/app/beneficios/%d/obtener", benefit.ID), nil).
		AssertRedirectContains("/app/cupones/")

	coupon, err := model.Query[models.Coupon]().WhereEq("benefit_id", benefit.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if coupon.Status != models.CouponGenerated {
		t.Fatalf("estado = %q, se esperaba generated", coupon.Status)
	}
	if got := coupon.ExpiresAt.Sub(coupon.GeneratedAt); got != 48*time.Hour {
		t.Fatalf("vigencia = %v, se esperaba 48h", got)
	}
	if coupon.Code() == "" {
		t.Fatal("el cupón debe conservar el código alternativo")
	}
	if coupon.CodeHash != coupons.Hash(coupon.Code()) {
		t.Fatal("el hash debe corresponder al código normalizado")
	}
	if coupons.QRContent(coupon.Code()) != "CLUBMAS-1:"+coupons.Normalize(coupon.Code()) {
		t.Fatal("el QR debe contener solo el código del cupón")
	}
}

func TestIssueCouponRejections(t *testing.T) {
	t.Run("membresía inactiva", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)
		now := date.Now(client.Context())
		merchant := createMerchant(t, client, "Comercio sin membresía", models.MerchantActive)
		category := createCategory(t, client, "General")
		benefit := createBenefit(t, client, merchant, category, "Beneficio", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

		client.ActingAs(&user).
			Post(fmt.Sprintf("/app/beneficios/%d/obtener", benefit.ID), nil).
			AssertForbidden()

		assertCouponCount(t, client, benefit.ID, 0)
	})

	t.Run("sin cupos", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)
		giveActiveMembership(t, client, user)
		now := date.Now(client.Context())
		merchant := createMerchant(t, client, "Comercio sin cupos", models.MerchantActive)
		category := createCategory(t, client, "General")
		benefit := createBenefit(t, client, merchant, category, "Beneficio agotado", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

		if _, err := db.Table("benefits").WhereEq("id", benefit.ID).Update(client.Context(), db.Values{"stock": 0}); err != nil {
			t.Fatal(err)
		}

		client.ActingAs(&user).
			Post(fmt.Sprintf("/app/beneficios/%d/obtener", benefit.ID), nil).
			AssertInvalid("benefit")

		assertCouponCount(t, client, benefit.ID, 0)
	})

	t.Run("fuera de horario", func(t *testing.T) {
		client := tests.New(t)
		wednesday := time.Date(2026, time.December, 9, 12, 0, 0, 0, time.UTC)
		client = client.TravelTo(wednesday)
		user := client.Create(factories.User)
		giveActiveMembership(t, client, user)
		now := date.Now(client.Context())
		merchant := createMerchant(t, client, "Comercio con horario", models.MerchantActive)
		category := createCategory(t, client, "General")
		benefit := createBenefit(t, client, merchant, category, "Beneficio fuera de horario", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

		if _, err := db.Table("benefits").WhereEq("id", benefit.ID).Update(client.Context(), db.Values{
			"weekly_schedule": models.JSON{"lunes": "00:00-23:59"},
		}); err != nil {
			t.Fatal(err)
		}

		client.ActingAs(&user).
			Post(fmt.Sprintf("/app/beneficios/%d/obtener", benefit.ID), nil).
			AssertInvalid("benefit")

		assertCouponCount(t, client, benefit.ID, 0)
	})

	t.Run("límite por beneficiario", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User)
		giveActiveMembership(t, client, user)
		now := date.Now(client.Context())
		merchant := createMerchant(t, client, "Comercio con límite", models.MerchantActive)
		category := createCategory(t, client, "General")
		benefit := createBenefit(t, client, merchant, category, "Beneficio limitado", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

		if _, err := db.Table("benefits").WhereEq("id", benefit.ID).Update(client.Context(), db.Values{"max_redemptions_per_member": 1}); err != nil {
			t.Fatal(err)
		}

		beneficiary := client.ActingAs(&user)
		beneficiary.Post(fmt.Sprintf("/app/beneficios/%d/obtener", benefit.ID), nil).AssertRedirectContains("/app/cupones/")
		beneficiary.Post(fmt.Sprintf("/app/beneficios/%d/obtener", benefit.ID), nil).AssertInvalid("benefit")

		assertCouponCount(t, client, benefit.ID, 1)
	})
}

func assertCouponCount(t *testing.T, client *laraveltest.Client, benefitID int64, want int) {
	t.Helper()

	count, err := model.Query[models.Coupon]().WhereEq("benefit_id", benefitID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != want {
		t.Fatalf("cupones = %d, se esperaba %d", count, want)
	}
}
