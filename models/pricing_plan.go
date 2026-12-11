package models

import "time"

type PricingPlan struct {
	ID                 int64      `json:"id"`
	OrganizationID     *int64     `json:"organization_id"`
	BenefitProgramKind *string    `json:"benefit_program_kind"`
	PricePerMember     int64      `json:"price_per_member"`
	StartsAt           *time.Time `json:"starts_at"`
	EndsAt             *time.Time `json:"ends_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	Organization *Organization `json:"organization,omitzero" model:"belongs_to"`
}

// IsCurrent indica si la tarifa rige en la fecha dada.
func (p *PricingPlan) IsCurrent(at time.Time) bool {
	if p.StartsAt != nil && p.StartsAt.After(at) {
		return false
	}
	if p.EndsAt != nil && !p.EndsAt.After(at) {
		return false
	}

	return true
}
