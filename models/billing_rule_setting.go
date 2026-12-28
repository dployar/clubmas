package models

import "time"

const (
	BillingRuleApproved = "approved"
	BillingRulePending  = "pending"

	RuleBillingAnchor              = "billing_anchor"
	RuleAdditionalChargeMode       = "additional_charge_mode"
	RuleReplacementChargeMode      = "replacement_charge_mode"
	RuleAnnualAdditionalChargeMode = "annual_additional_charge_mode"
	RuleTaxRatePercent             = "tax_rate_percent"
	RuleOverdueNoticeDays          = "overdue_notice_days"
	RuleOverdueSuspendDays         = "overdue_suspend_days"

	AnchorDayOne              = "day_1"
	AnchorContractAnniv       = "contract_anniversary"
	ChargeActivationPeriod    = "activation_period"
	ChargeNextCutoff          = "next_cutoff"
	ReplacementReusePaid      = "reuse_paid_capacity"
	ReplacementChargeNew      = "charge_new"
	AnnualComplementRemaining = "remaining_months_including_activation"
	AnnualComplementNextYear  = "next_year"
)

// BillingRuleSetting es una versión tipada de una regla comercial. Una regla
// pending nunca habilita efectos económicos reales.
type BillingRuleSetting struct {
	ID             int64      `json:"id"`
	RuleKey        string     `json:"rule_key"`
	Status         string     `json:"status"`
	IntegerValue   *int64     `json:"integer_value,omitempty"`
	TextValue      *string    `json:"text_value,omitempty"`
	BooleanValue   *bool      `json:"boolean_value,omitempty"`
	ApprovedBy     *string    `json:"approved_by,omitempty"`
	ApprovedAt     *time.Time `json:"approved_at,omitempty"`
	SourceRef      *string    `json:"source_ref,omitempty"`
	EffectiveFrom  time.Time  `json:"effective_from"`
	EffectiveUntil *time.Time `json:"effective_until,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (r *BillingRuleSetting) IsEffective(at time.Time) bool {
	if r.EffectiveFrom.After(at) {
		return false
	}
	if r.EffectiveUntil != nil && !at.Before(*r.EffectiveUntil) {
		return false
	}
	return true
}
