package models

import "time"

const (
	BenefitPercentage     = "percentage"
	BenefitFixedAmount    = "fixed_amount"
	BenefitPreferredPrice = "preferred_price"
	BenefitPromotion      = "promotion"
	BenefitFree           = "free"
	BenefitCourtesy       = "courtesy"

	BenefitDraft           = "draft"
	BenefitPendingApproval = "pending_approval"
	BenefitRejected        = "rejected"
	BenefitPublished       = "published"
	BenefitSuspended       = "suspended"
	BenefitArchived        = "archived"
)

var benefitTransitions = map[string][]string{
	BenefitDraft:           {BenefitPendingApproval},
	BenefitPendingApproval: {BenefitPublished, BenefitRejected},
	BenefitRejected:        {BenefitDraft, BenefitPendingApproval},
	BenefitPublished:       {BenefitSuspended, BenefitArchived, BenefitPendingApproval},
	BenefitSuspended:       {BenefitPublished, BenefitArchived},
	BenefitArchived:        {},
}

type Benefit struct {
	ID                      int64      `json:"id"`
	MerchantID              int64      `json:"merchant_id"`
	CategoryID              int64      `json:"category_id"`
	Title                   string     `json:"title"`
	Description             string     `json:"description"`
	Type                    string     `json:"type"`
	RegularPrice            *int64     `json:"regular_price"`
	DiscountValue           *int64     `json:"discount_value"`
	PreferredPrice          *int64     `json:"preferred_price"`
	Conditions              string     `json:"conditions"`
	StartsAt                time.Time  `json:"starts_at"`
	EndsAt                  time.Time  `json:"ends_at"`
	WeeklySchedule          *JSON      `json:"weekly_schedule"`
	CouponValidHours        int        `json:"coupon_valid_hours"`
	MaxRedemptionsPerMember *int       `json:"max_redemptions_per_member"`
	MaxRedemptionsPerDay    *int       `json:"max_redemptions_per_day"`
	Stock                   *int       `json:"stock"`
	NoAccumulation          bool       `json:"no_accumulation"`
	IsFeatured              bool       `json:"is_featured"`
	Status                  string     `json:"status"`
	ApprovedBy              *int64     `json:"approved_by"`
	ApprovedAt              *time.Time `json:"approved_at"`
	CreatedBy               int64      `json:"created_by"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`

	Merchant        *Merchant       `json:"merchant,omitzero" model:"belongs_to"`
	Category        *Category       `json:"category,omitzero" model:"belongs_to"`
	BenefitBranches []BenefitBranch `json:"benefit_branches,omitzero" model:"has_many"`
}

func (b *Benefit) CanTransitionTo(status string) bool {
	for _, allowed := range benefitTransitions[b.Status] {
		if allowed == status {
			return true
		}
	}

	return false
}

// IsAvailable indica si el beneficio puede mostrarse como disponible.
func (b *Benefit) IsAvailable(merchantActive bool, now time.Time) bool {
	return b.Status == BenefitPublished && b.EndsAt.After(now) && merchantActive
}
