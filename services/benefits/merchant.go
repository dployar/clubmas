package benefits

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/tenancy"
)

var (
	// ErrBenefitNotOwned indica que el beneficio pertenece a otro comercio.
	ErrBenefitNotOwned = errors.New("el beneficio no pertenece a tu comercio")
	// ErrInvalidBranch indica que la sucursal no pertenece al comercio.
	ErrInvalidBranch = errors.New("la sucursal no pertenece a tu comercio")
)

type MerchantBenefitInput struct {
	CategoryID              int64
	Title                   string
	Description             string
	Type                    string
	RegularPrice            *int64
	DiscountValue           *int64
	PreferredPrice          *int64
	Conditions              string
	StartsAt                time.Time
	EndsAt                  time.Time
	WeeklySchedule          models.JSON
	CouponValidHours        int
	MaxRedemptionsPerMember *int
	MaxRedemptionsPerDay    *int
	Stock                   *int
	NoAccumulation          bool
	BranchIDs               []int64
}

// CreateMerchantBenefit crea un beneficio pendiente de aprobación.
func CreateMerchantBenefit(ctx context.Context, merchant *models.Merchant, input MerchantBenefitInput, actor *models.User, ip string) (*models.Benefit, error) {
	if err := validateBranches(ctx, merchant.ID, input.BranchIDs); err != nil {
		return nil, err
	}

	benefit := models.Benefit{
		MerchantID:              merchant.ID,
		CategoryID:              input.CategoryID,
		Title:                   input.Title,
		Description:             input.Description,
		Type:                    input.Type,
		RegularPrice:            input.RegularPrice,
		DiscountValue:           input.DiscountValue,
		PreferredPrice:          input.PreferredPrice,
		Conditions:              input.Conditions,
		StartsAt:                input.StartsAt,
		EndsAt:                  input.EndsAt,
		WeeklySchedule:          &input.WeeklySchedule,
		CouponValidHours:        input.CouponValidHours,
		MaxRedemptionsPerMember: input.MaxRedemptionsPerMember,
		MaxRedemptionsPerDay:    input.MaxRedemptionsPerDay,
		Stock:                   input.Stock,
		NoAccumulation:          input.NoAccumulation,
		Status:                  models.BenefitPendingApproval,
		CreatedBy:               actor.ID,
	}
	if err := model.Create(ctx, &benefit); err != nil {
		return nil, err
	}

	if err := syncBranches(ctx, benefit.ID, input.BranchIDs); err != nil {
		return nil, err
	}
	if err := auditBenefit(ctx, actor, "benefit.created_by_merchant", benefit.ID, ip); err != nil {
		return nil, err
	}

	return &benefit, nil
}

// UpdateMerchantBenefit edita un beneficio propio y lo devuelve a revisión.
func UpdateMerchantBenefit(ctx context.Context, merchant *models.Merchant, benefit *models.Benefit, input MerchantBenefitInput, actor *models.User, ip string) error {
	if benefit.MerchantID != merchant.ID {
		return ErrBenefitNotOwned
	}
	if err := validateBranches(ctx, merchant.ID, input.BranchIDs); err != nil {
		return err
	}

	if err := model.Update(ctx, benefit, db.Values{
		"category_id":                input.CategoryID,
		"title":                      input.Title,
		"description":                input.Description,
		"type":                       input.Type,
		"regular_price":              input.RegularPrice,
		"discount_value":             input.DiscountValue,
		"preferred_price":            input.PreferredPrice,
		"conditions":                 input.Conditions,
		"starts_at":                  input.StartsAt,
		"ends_at":                    input.EndsAt,
		"weekly_schedule":            input.WeeklySchedule,
		"coupon_valid_hours":         input.CouponValidHours,
		"max_redemptions_per_member": input.MaxRedemptionsPerMember,
		"max_redemptions_per_day":    input.MaxRedemptionsPerDay,
		"stock":                      input.Stock,
		"no_accumulation":            input.NoAccumulation,
		"status":                     models.BenefitPendingApproval,
		"approved_by":                nil,
		"approved_at":                nil,
	}); err != nil {
		return err
	}

	if err := syncBranches(ctx, benefit.ID, input.BranchIDs); err != nil {
		return err
	}

	return auditBenefit(ctx, actor, "benefit.updated_by_merchant", benefit.ID, ip)
}

// SuspendMerchantBenefit suspende un beneficio del comercio.
func SuspendMerchantBenefit(ctx context.Context, merchant *models.Merchant, benefit *models.Benefit, actor *models.User, ip string) error {
	if benefit.MerchantID != merchant.ID {
		return ErrBenefitNotOwned
	}

	if err := model.Update(ctx, benefit, db.Values{"status": models.BenefitSuspended}); err != nil {
		return err
	}

	return auditBenefit(ctx, actor, "benefit.suspended_by_merchant", benefit.ID, ip)
}

func validateBranches(ctx context.Context, merchantID int64, branchIDs []int64) error {
	for _, branchID := range branchIDs {
		exists, err := model.Query[models.MerchantBranch]().
			WhereEq("id", branchID).
			WhereEq("merchant_id", merchantID).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			return ErrInvalidBranch
		}
	}

	return nil
}

func syncBranches(ctx context.Context, benefitID int64, branchIDs []int64) error {
	if _, err := db.Table("benefit_branch").WhereEq("benefit_id", benefitID).Delete(ctx); err != nil {
		return err
	}

	for _, branchID := range branchIDs {
		if err := model.Create(ctx, &models.BenefitBranch{BenefitID: benefitID, BranchID: branchID}); err != nil {
			return err
		}
	}

	return nil
}

func auditBenefit(ctx context.Context, actor *models.User, action string, benefitID int64, ip string) error {
	if actor == nil {
		return nil
	}

	return tenancy.Write(ctx, &actor.ID, action, "benefit", benefitID, map[string]any{}, ip)
}
