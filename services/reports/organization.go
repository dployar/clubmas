package reports

import (
	"context"
	"sort"
	"time"
	"uuid"

	"go.laravel.com/model"

	"app/models"
)

type CategoryStat struct {
	Name    string `json:"name"`
	Count   int    `json:"count"`
	Savings int64  `json:"savings"`
}

type MonthlyStat struct {
	Month   string `json:"month"`
	Coupons int    `json:"coupons"`
	Savings int64  `json:"savings"`
}

// BenefitStat resume el uso de una oferta concreta.
type BenefitStat struct {
	Title   string `json:"title"`
	Count   int    `json:"count"`
	Savings int64  `json:"savings"`
}

type OrganizationReport struct {
	EnabledMembers    int            `json:"enabled_members"`
	RegisteredMembers int            `json:"registered_members"`
	MembersWithUsage  int            `json:"members_with_usage"`
	CouponsUsed       int            `json:"coupons_used"`
	RepeatUsers       int            `json:"repeat_users"`
	Savings           int64          `json:"savings"`
	EstimatedAmount   int64          `json:"estimated_amount"`
	TopCategories     []CategoryStat `json:"top_categories"`
	TopBenefits       []BenefitStat  `json:"top_benefits"`
	Monthly           []MonthlyStat  `json:"monthly"`
}

// Organization agrega adopción, utilización, ahorro, categorías y evolución
// mensual de una institución, acotado al período indicado.
func Organization(ctx context.Context, organizationID int64, from, to time.Time) (*OrganizationReport, error) {
	report := &OrganizationReport{TopCategories: []CategoryStat{}, TopBenefits: []BenefitStat{}, Monthly: []MonthlyStat{}}

	memberships, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organizationID).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(memberships))
	for _, membership := range memberships {
		ids = append(ids, membership.ID)
		if membership.Status == models.MembershipActive {
			report.EnabledMembers++
		}
		if membership.UserID != nil {
			report.RegisteredMembers++
		}
	}
	if len(ids) == 0 {
		return report, nil
	}

	coupons, err := model.Query[models.Coupon]().
		WhereIn("organization_membership_id", ids).
		With("benefit.category").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	couponIDs := make([]uuid.UUID, 0, len(coupons))
	byID := make(map[uuid.UUID]models.Coupon, len(coupons))
	for _, coupon := range coupons {
		key := coupon.ID
		couponIDs = append(couponIDs, key)
		byID[key] = coupon
	}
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

	usageMembers := map[int64]int{}
	categories := map[string]*CategoryStat{}
	benefits := map[string]*BenefitStat{}
	months := map[string]*MonthlyStat{}
	location, _ := time.LoadLocation("America/Asuncion")

	for _, redemption := range redemptions {
		coupon, ok := byID[redemption.CouponID]
		if !ok {
			continue
		}

		report.Savings += redemption.AmountSaved
		usageMembers[coupon.OrganizationMembershipID]++

		if coupon.Benefit != nil && coupon.Benefit.Category != nil {
			name := coupon.Benefit.Category.Name
			stat, ok := categories[name]
			if !ok {
				stat = &CategoryStat{Name: name}
				categories[name] = stat
			}
			stat.Count++
			stat.Savings += redemption.AmountSaved
		}

		if coupon.Benefit != nil {
			title := coupon.Benefit.Title
			stat, ok := benefits[title]
			if !ok {
				stat = &BenefitStat{Title: title}
				benefits[title] = stat
			}
			stat.Count++
			stat.Savings += redemption.AmountSaved
		}

		month := redemption.RedeemedAt
		if location != nil {
			month = month.In(location)
		}
		key := month.Format("2006-01")
		stat, ok := months[key]
		if !ok {
			stat = &MonthlyStat{Month: key}
			months[key] = stat
		}
		stat.Coupons++
		stat.Savings += redemption.AmountSaved
	}

	report.CouponsUsed = len(redemptions)
	report.MembersWithUsage = len(usageMembers)
	for _, uses := range usageMembers {
		if uses > 1 {
			report.RepeatUsers++
		}
	}

	for _, stat := range categories {
		report.TopCategories = append(report.TopCategories, *stat)
	}
	sort.Slice(report.TopCategories, func(i, j int) bool {
		return report.TopCategories[i].Count > report.TopCategories[j].Count
	})

	for _, stat := range benefits {
		report.TopBenefits = append(report.TopBenefits, *stat)
	}
	sort.Slice(report.TopBenefits, func(i, j int) bool {
		return report.TopBenefits[i].Count > report.TopBenefits[j].Count
	})

	for _, stat := range months {
		report.Monthly = append(report.Monthly, *stat)
	}
	sort.Slice(report.Monthly, func(i, j int) bool {
		return report.Monthly[i].Month < report.Monthly[j].Month
	})

	return report, nil
}
