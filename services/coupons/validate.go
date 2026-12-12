package coupons

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	ReasonNotFound             = "not_found"
	ReasonUsed                 = "used"
	ReasonExpired              = "expired"
	ReasonCancelled            = "cancelled"
	ReasonWrongMerchant        = "wrong_merchant"
	ReasonWrongBranch          = "wrong_branch"
	ReasonMembershipInactive   = "membership_inactive"
	ReasonBenefitUnavailable   = "benefit_unavailable"
	ReasonMerchantInactive     = "merchant_inactive"
	ReasonMembershipSuspended  = "membership_suspended"
	ReasonSubscriptionInactive = "subscription_inactive"
	ReasonNoStock              = "no_stock"
	ReasonMemberLimit          = "member_limit"
	ReasonDailyLimit           = "daily_limit"
)

type Discount struct {
	Type         string `json:"type"`
	Value        int64  `json:"value"`
	RegularPrice *int64 `json:"regular_price"`
	FinalPrice   *int64 `json:"final_price"`
	Saved        int64  `json:"saved"`
}

type Result struct {
	Valid      bool                    `json:"valid"`
	Reason     string                  `json:"reason,omitempty"`
	Code       string                  `json:"code,omitempty"`
	Employee   Party                   `json:"employee,omitempty"`
	Prices     Prices                  `json:"prices"`
	Benefit    *models.Benefit         `json:"benefit,omitempty"`
	Merchant   *models.Merchant        `json:"merchant,omitempty"`
	Branch     *models.MerchantBranch  `json:"branch,omitempty"`
	Branches   []models.MerchantBranch `json:"branches,omitempty"`
	Discount   Discount                `json:"discount"`
	ExpiresAt  *time.Time              `json:"expires_at,omitempty"`
	Conditions string                  `json:"conditions,omitempty"`
}

// Validate consulta la validez de un cupón sin modificar nada.
func Validate(ctx context.Context, code string, merchantID, branchID int64) (*Result, error) {
	coupon, err := model.Query[models.Coupon]().
		WhereEq("code_hash", Hash(code)).
		With("benefit", "organization_membership").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return &Result{Valid: false, Reason: ReasonNotFound}, nil
		}
		return nil, err
	}

	return check(ctx, &coupon, code, merchantID, branchID)
}

// ValidateByID consulta la validez de un cupón a partir de su identificador.
func ValidateByID(ctx context.Context, couponID string, merchantID, branchID int64) (*Result, error) {
	coupon, err := model.Query[models.Coupon]().
		WhereEq("id", couponID).
		With("benefit", "organization_membership").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return &Result{Valid: false, Reason: ReasonNotFound}, nil
		}
		return nil, err
	}

	return check(ctx, &coupon, coupon.Code(), merchantID, branchID)
}

func check(ctx context.Context, coupon *models.Coupon, code string, merchantID, branchID int64) (*Result, error) {
	now := date.Now(ctx)
	result := &Result{
		Code:      Normalize(code),
		ExpiresAt: &coupon.ExpiresAt,
	}

	if coupon.Status == models.CouponUsed {
		result.Reason = ReasonUsed
		return result, nil
	}
	if coupon.Status == models.CouponCancelled {
		result.Reason = ReasonCancelled
		return result, nil
	}
	if coupon.IsExpired(now) {
		result.Reason = ReasonExpired
		return result, nil
	}

	membership := coupon.OrganizationMembership
	if membership == nil {
		found, err := model.Query[models.OrganizationMembership]().Find(ctx, coupon.OrganizationMembershipID)
		if err != nil {
			return nil, err
		}
		membership = &found
	}
	if membership.Status != models.MembershipActive {
		result.Reason = ReasonMembershipInactive
		return result, nil
	}

	subscription, err := model.Query[models.Subscription]().
		WhereEq("organization_id", membership.OrganizationID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			result.Reason = ReasonSubscriptionInactive
			return result, nil
		}
		return nil, err
	}
	if !subscription.IsEnabled(now) {
		result.Reason = ReasonSubscriptionInactive
		return result, nil
	}

	benefit := coupon.Benefit
	if benefit == nil {
		found, err := model.Query[models.Benefit]().Find(ctx, coupon.BenefitID)
		if err != nil {
			return nil, err
		}
		benefit = &found
	}
	result.Benefit = benefit
	result.Conditions = benefit.Conditions

	merchant, err := model.Query[models.Merchant]().Find(ctx, benefit.MerchantID)
	if err != nil {
		return nil, err
	}
	result.Merchant = &merchant

	if !merchant.IsActive() {
		result.Reason = ReasonMerchantInactive
		return result, nil
	}
	if merchant.ID != merchantID {
		result.Reason = ReasonWrongMerchant
		return result, nil
	}
	if benefit.Status != models.BenefitPublished || benefit.EndsAt.Before(now) || benefit.StartsAt.After(now) {
		result.Reason = ReasonBenefitUnavailable
		return result, nil
	}

	branches, err := branchesForBenefit(ctx, benefit.ID)
	if err != nil {
		return nil, err
	}
	result.Branches = branches

	if branchID > 0 {
		branch, err := model.Query[models.MerchantBranch]().Find(ctx, branchID)
		if err != nil {
			return nil, err
		}
		if branch.MerchantID != merchant.ID || !containsBranch(branches, branch.ID) {
			result.Reason = ReasonWrongBranch
			return result, nil
		}
		result.Branch = &branch
	}

	party, err := Enrich(ctx, coupon)
	if err != nil {
		return nil, err
	}

	result.Employee = party
	result.Prices = PricesFor(*benefit)
	result.Valid = true
	result.Discount = discountFor(benefit)

	return result, nil
}

func discountFor(benefit *models.Benefit) Discount {
	prices := PricesFor(*benefit)

	discount := Discount{
		Type:         benefit.Type,
		Saved:        prices.Savings,
		RegularPrice: prices.RegularPrice,
		FinalPrice:   prices.FinalPrice,
	}
	if benefit.DiscountValue != nil {
		discount.Value = *benefit.DiscountValue
	}

	return discount
}

func branchesForBenefit(ctx context.Context, benefitID int64) ([]models.MerchantBranch, error) {
	links, err := model.Query[models.BenefitBranch]().
		WhereEq("benefit_id", benefitID).
		With("branch").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	branches := make([]models.MerchantBranch, 0, len(links))
	for _, link := range links {
		if link.Branch != nil {
			branches = append(branches, *link.Branch)
		}
	}

	return branches, nil
}

func containsBranch(branches []models.MerchantBranch, branchID int64) bool {
	for _, branch := range branches {
		if branch.ID == branchID {
			return true
		}
	}

	return false
}
