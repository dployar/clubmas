package models

import "time"

const (
	// PlanCurrencyPYG es la única moneda admitida en el MVP.
	PlanCurrencyPYG = "PYG"
)

type PricingPlan struct {
	ID                    int64      `json:"id"`
	OrganizationID        *int64     `json:"organization_id"`
	BenefitProgramKind    *string    `json:"benefit_program_kind"`
	PricePerMember        int64      `json:"price_per_member"`
	MinimumFee            int64      `json:"minimum_fee"`
	IncludedMembers       int        `json:"included_members"`
	AnnualDiscountPercent int        `json:"annual_discount_percent" db:",default"`
	ProtectionMonths      int        `json:"protection_months" db:",default"`
	Currency              string     `json:"currency" db:",default"`
	Notes                 *string    `json:"notes"`
	CreatedBy             *int64     `json:"created_by"`
	StartsAt              *time.Time `json:"starts_at"`
	EndsAt                *time.Time `json:"ends_at"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`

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

// Overlaps indica si dos tarifas del mismo alcance se solapan en el tiempo.
func (p *PricingPlan) Overlaps(other *PricingPlan) bool {
	sameScope := p.OrganizationID == nil && other.OrganizationID == nil
	if p.OrganizationID != nil && other.OrganizationID != nil {
		sameScope = *p.OrganizationID == *other.OrganizationID
	}
	if !sameScope {
		return false
	}
	if p.BenefitProgramKind == nil || other.BenefitProgramKind == nil {
		sameScope = p.BenefitProgramKind == nil && other.BenefitProgramKind == nil
	} else {
		sameScope = *p.BenefitProgramKind == *other.BenefitProgramKind
	}
	if !sameScope {
		return false
	}

	// Una vigencia nula representa "desde siempre" o "sin fecha de fin".
	// Los intervalos son semiabiertos: [starts_at, ends_at).
	if p.StartsAt != nil && other.EndsAt != nil && !p.StartsAt.Before(*other.EndsAt) {
		return false
	}
	if other.StartsAt != nil && p.EndsAt != nil && !other.StartsAt.Before(*p.EndsAt) {
		return false
	}

	return true
}
