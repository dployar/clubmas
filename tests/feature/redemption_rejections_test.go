package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/services/coupons"
	"app/tests"
)

func TestCouponValidationRejections(t *testing.T) {
	now := time.Now()

	cases := []struct {
		name   string
		reason string
		setup  func(t *testing.T, client *laraveltest.Client, membership *models.OrganizationMembership, merchant *models.Merchant, benefit *models.Benefit, coupon *models.Coupon) (int64, int64)
	}{
		{
			name:   "utilizado",
			reason: coupons.ReasonUsed,
			setup: func(t *testing.T, client *laraveltest.Client, _ *models.OrganizationMembership, _ *models.Merchant, _ *models.Benefit, coupon *models.Coupon) (int64, int64) {
				if _, err := db.Table("coupons").WhereEq("id", coupon.ID).Update(client.Context(), db.Values{"status": models.CouponUsed}); err != nil {
					t.Fatal(err)
				}
				return 0, 0
			},
		},
		{
			name:   "vencido",
			reason: coupons.ReasonExpired,
			setup: func(t *testing.T, client *laraveltest.Client, _ *models.OrganizationMembership, _ *models.Merchant, _ *models.Benefit, coupon *models.Coupon) (int64, int64) {
				if _, err := db.Table("coupons").WhereEq("id", coupon.ID).Update(client.Context(), db.Values{"expires_at": now.Add(-time.Hour)}); err != nil {
					t.Fatal(err)
				}
				return 0, 0
			},
		},
		{
			name:   "cancelado",
			reason: coupons.ReasonCancelled,
			setup: func(t *testing.T, client *laraveltest.Client, _ *models.OrganizationMembership, _ *models.Merchant, _ *models.Benefit, coupon *models.Coupon) (int64, int64) {
				if _, err := db.Table("coupons").WhereEq("id", coupon.ID).Update(client.Context(), db.Values{"status": models.CouponCancelled}); err != nil {
					t.Fatal(err)
				}
				return 0, 0
			},
		},
		{
			name:   "otro comercio",
			reason: coupons.ReasonWrongMerchant,
			setup: func(_ *testing.T, _ *laraveltest.Client, _ *models.OrganizationMembership, merchant *models.Merchant, _ *models.Benefit, _ *models.Coupon) (int64, int64) {
				return merchant.ID + 1000, 0
			},
		},
		{
			name:   "otra sucursal",
			reason: coupons.ReasonWrongBranch,
			setup: func(t *testing.T, client *laraveltest.Client, _ *models.OrganizationMembership, merchant *models.Merchant, _ *models.Benefit, _ *models.Coupon) (int64, int64) {
				other := createBranch(t, client, *merchant, "Ciudad del Este")
				return merchant.ID, other.ID
			},
		},
		{
			name:   "membresía inactiva",
			reason: coupons.ReasonMembershipInactive,
			setup: func(t *testing.T, client *laraveltest.Client, membership *models.OrganizationMembership, _ *models.Merchant, _ *models.Benefit, _ *models.Coupon) (int64, int64) {
				if _, err := db.Table("organization_memberships").WhereEq("id", membership.ID).Update(client.Context(), db.Values{"status": models.MembershipSuspended}); err != nil {
					t.Fatal(err)
				}
				return 0, 0
			},
		},
		{
			name:   "beneficio no disponible",
			reason: coupons.ReasonBenefitUnavailable,
			setup: func(t *testing.T, client *laraveltest.Client, _ *models.OrganizationMembership, _ *models.Merchant, benefit *models.Benefit, _ *models.Coupon) (int64, int64) {
				if _, err := db.Table("benefits").WhereEq("id", benefit.ID).Update(client.Context(), db.Values{"status": models.BenefitSuspended}); err != nil {
					t.Fatal(err)
				}
				return 0, 0
			},
		},
		{
			name:   "comercio inactivo",
			reason: coupons.ReasonMerchantInactive,
			setup: func(t *testing.T, client *laraveltest.Client, _ *models.OrganizationMembership, merchant *models.Merchant, _ *models.Benefit, _ *models.Coupon) (int64, int64) {
				if _, err := db.Table("merchants").WhereEq("id", merchant.ID).Update(client.Context(), db.Values{"status": models.MerchantInactive}); err != nil {
					t.Fatal(err)
				}
				return 0, 0
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			_, membership, merchant, benefit, branch := redemptionBase(t, client)
			coupon := createCoupon(t, client, membership, benefit, "ABCD-EFGH-JKLM-NPQR", models.CouponGenerated, now, now.Add(48*time.Hour))

			merchantID, branchID := tc.setup(t, client, &membership, &merchant, &benefit, &coupon)
			if merchantID == 0 {
				merchantID = merchant.ID
			}
			if branchID == 0 {
				branchID = branch.ID
			}

			result, err := coupons.Validate(client.Context(), coupon.Code(), merchantID, branchID)
			if err != nil {
				t.Fatal(err)
			}
			if result.Valid {
				t.Fatal("el cupón no debería ser válido")
			}
			if result.Reason != tc.reason {
				t.Fatalf("motivo = %q, se esperaba %q", result.Reason, tc.reason)
			}
		})
	}
}
