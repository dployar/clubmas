package coupons

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/tenancy"
)

// Redeem confirma un canje de forma atómica y única.
func Redeem(ctx context.Context, code string, merchantID, branchID, operatorID int64, ip string) (*Result, error) {
	var result *Result

	err := db.Transaction(ctx, func(ctx context.Context) error {
		coupon, err := model.Query[models.Coupon]().
			WhereEq("code_hash", Hash(code)).
			With("benefit", "organization_membership").
			LockForUpdate().
			First(ctx)
		if db.IsNotFound(err) {
			result = &Result{Valid: false, Reason: ReasonNotFound}
			return nil
		}
		if err != nil {
			return err
		}

		checked, err := check(ctx, &coupon, code, merchantID, branchID)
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

		redemption := models.Redemption{
			CouponID:         coupon.ID,
			MerchantBranchID: branchID,
			RedeemedBy:       operatorID,
			RedeemedAt:       now,
			AmountSaved:      checked.Discount.Saved,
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
