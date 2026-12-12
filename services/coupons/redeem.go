package coupons

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/tenancy"
)

// Redeem confirma un canje de forma atómica y única por código.
func Redeem(ctx context.Context, code string, merchantID, branchID, operatorID int64, ip string) (*Result, error) {
	return redeemBy(ctx, func(ctx context.Context) (*models.Coupon, error) {
		coupon, err := model.Query[models.Coupon]().
			WhereEq("code_hash", Hash(code)).
			With("benefit", "organization_membership").
			LockForUpdate().
			First(ctx)
		if err != nil {
			return nil, err
		}

		return &coupon, nil
	}, code, merchantID, branchID, operatorID, ip)
}

// RedeemByID confirma un canje de forma atómica a partir del identificador del cupón.
func RedeemByID(ctx context.Context, couponID string, merchantID, branchID, operatorID int64, ip string) (*Result, error) {
	return redeemBy(ctx, func(ctx context.Context) (*models.Coupon, error) {
		coupon, err := model.Query[models.Coupon]().
			WhereEq("id", couponID).
			With("benefit", "organization_membership").
			LockForUpdate().
			First(ctx)
		if err != nil {
			return nil, err
		}

		return &coupon, nil
	}, "", merchantID, branchID, operatorID, ip)
}

func redeemBy(ctx context.Context, load func(context.Context) (*models.Coupon, error), code string, merchantID, branchID, operatorID int64, ip string) (*Result, error) {
	var result *Result

	err := db.Transaction(ctx, func(ctx context.Context) error {
		coupon, err := load(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				result = &Result{Valid: false, Reason: ReasonNotFound}
				return nil
			}
			return err
		}

		checked, err := check(ctx, coupon, code, merchantID, branchID)
		if err != nil {
			return err
		}
		if !checked.Valid {
			result = checked
			return nil
		}
		if branchID == 0 || checked.Branch == nil {
			checked.Valid = false
			checked.Reason = ReasonWrongBranch
			result = checked
			return nil
		}
		if err := checkLimits(ctx, coupon); err != nil {
			checked.Valid = false
			checked.Reason = reasonForLimit(err)
			result = checked
			return nil
		}

		now := date.Now(ctx)
		changed, err := db.Table("coupons").
			WhereEq("id", coupon.ID).
			WhereEq("status", models.CouponGenerated).
			Where("expires_at", ">", now).
			Update(ctx, db.Values{"status": models.CouponUsed, "used_at": now})
		if err != nil {
			return err
		}
		if changed == 0 {
			fresh, err := model.Query[models.Coupon]().Find(ctx, coupon.ID)
			if err != nil {
				return err
			}
			checked.Valid = false
			if fresh.Status == models.CouponUsed || fresh.Status == models.CouponCancelled {
				checked.Reason = fresh.Status
			} else {
				checked.Reason = ReasonExpired
			}
			result = checked
			return nil
		}

		amountCharged := int64(0)
		if checked.Prices.FinalPrice != nil {
			amountCharged = *checked.Prices.FinalPrice
		}

		redemption := models.Redemption{
			CouponID:         coupon.ID,
			MerchantBranchID: branchID,
			RedeemedBy:       operatorID,
			RedeemedAt:       now,
			AmountSaved:      checked.Prices.Savings,
			AmountCharged:    amountCharged,
		}
		if err := model.Create(ctx, &redemption); err != nil {
			if db.IsUniqueViolation(err) {
				checked.Valid = false
				checked.Reason = ReasonUsed
				result = checked
				return nil
			}
			return err
		}

		if err := tenancy.Write(ctx, &operatorID, "coupon.redeemed", "coupon", 0, map[string]any{
			"coupon_id":          coupon.ID.String(),
			"merchant_branch_id": branchID,
			"amount_saved":       redemption.AmountSaved,
			"amount_charged":     redemption.AmountCharged,
		}, ip); err != nil {
			return err
		}

		checked.Valid = true
		result = checked

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

// checkLimits revalida stock y límites por empleado y por día al canjear.
func checkLimits(ctx context.Context, coupon *models.Coupon) error {
	benefit := coupon.Benefit
	if benefit == nil {
		found, err := model.Query[models.Benefit]().Find(ctx, coupon.BenefitID)
		if err != nil {
			return err
		}
		benefit = &found
	}

	now := date.Now(ctx)

	if benefit.Stock != nil {
		used, err := model.Query[models.Redemption]().
			Join("coupons", "coupons.id", "=", "redemptions.coupon_id").
			WhereEq("coupons.benefit_id", benefit.ID).
			Count(ctx)
		if err != nil {
			return err
		}
		if used >= *benefit.Stock {
			return ErrNoStock
		}
	}

	if benefit.MaxRedemptionsPerMember != nil {
		used, err := model.Query[models.Redemption]().
			Join("coupons", "coupons.id", "=", "redemptions.coupon_id").
			WhereEq("coupons.organization_membership_id", coupon.OrganizationMembershipID).
			WhereEq("coupons.benefit_id", benefit.ID).
			Count(ctx)
		if err != nil {
			return err
		}
		if used >= *benefit.MaxRedemptionsPerMember {
			return ErrMemberLimit
		}
	}

	if benefit.MaxRedemptionsPerDay != nil {
		today, err := startOfLocalDay(now)
		if err != nil {
			return err
		}
		usedToday, err := model.Query[models.Redemption]().
			Join("coupons", "coupons.id", "=", "redemptions.coupon_id").
			WhereEq("coupons.organization_membership_id", coupon.OrganizationMembershipID).
			WhereEq("coupons.benefit_id", benefit.ID).
			Where("redemptions.redeemed_at", ">=", today).
			Count(ctx)
		if err != nil {
			return err
		}
		if usedToday >= *benefit.MaxRedemptionsPerDay {
			return ErrDailyLimit
		}
	}

	return nil
}

func reasonForLimit(err error) string {
	switch err {
	case ErrNoStock:
		return ReasonNoStock
	case ErrMemberLimit:
		return ReasonMemberLimit
	case ErrDailyLimit:
		return ReasonDailyLimit
	default:
		return ReasonBenefitUnavailable
	}
}
