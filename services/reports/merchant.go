package reports

import (
	"context"
	"sort"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type MerchantReport struct {
	ActiveBenefits   int           `json:"active_benefits"`
	CouponsGenerated int           `json:"coupons_generated"`
	CouponsUsed      int           `json:"coupons_used"`
	RedemptionRate   float64       `json:"redemption_rate"`
	Monthly          []MonthlyStat `json:"monthly"`
}

// Merchant calcula los indicadores de un comercio en un período.
func Merchant(ctx context.Context, merchantID int64, from, to time.Time) (*MerchantReport, error) {
	now := date.Now(ctx)
	report := &MerchantReport{Monthly: []MonthlyStat{}}

	benefits, err := model.Query[models.Benefit]().WhereEq("merchant_id", merchantID).Get(ctx)
	if err != nil {
		return nil, err
	}

	benefitIDs := make([]int64, 0, len(benefits))
	for _, benefit := range benefits {
		benefitIDs = append(benefitIDs, benefit.ID)
		if benefit.Status == models.BenefitPublished && benefit.EndsAt.After(now) && !benefit.StartsAt.After(now) {
			report.ActiveBenefits++
		}
	}
	if len(benefitIDs) == 0 {
		return report, nil
	}

	coupons, err := model.Query[models.Coupon]().
		WhereIn("benefit_id", benefitIDs).
		Where("generated_at", ">=", from).
		Where("generated_at", "<=", to).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	couponIDs := make([]uuid.UUID, 0, len(coupons))
	for _, coupon := range coupons {
		couponIDs = append(couponIDs, coupon.ID)
	}
	report.CouponsGenerated = len(coupons)
	if len(couponIDs) == 0 {
		return report, nil
	}

	redemptions, err := model.Query[models.Redemption]().
		WhereIn("coupon_id", couponIDs).
		Where("redeemed_at", ">=", from).
		Where("redeemed_at", "<=", to).
		OrderBy("redeemed_at").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	report.CouponsUsed = len(redemptions)
	if report.CouponsGenerated > 0 {
		report.RedemptionRate = float64(report.CouponsUsed) / float64(report.CouponsGenerated) * 100
	}

	months := map[string]*MonthlyStat{}
	for _, redemption := range redemptions {
		key := redemption.RedeemedAt.Format("2006-01")
		stat, ok := months[key]
		if !ok {
			stat = &MonthlyStat{Month: key}
			months[key] = stat
		}
		stat.Coupons++
		stat.Savings += redemption.AmountSaved
	}
	for _, stat := range months {
		report.Monthly = append(report.Monthly, *stat)
	}
	sort.Slice(report.Monthly, func(i, j int) bool {
		return report.Monthly[i].Month < report.Monthly[j].Month
	})

	return report, nil
}
