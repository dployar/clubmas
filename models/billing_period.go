package models

import "time"

const (
	BillingPeriodOpen          = "open"
	BillingPeriodPendingReview = "pending_review"
	BillingPeriodClosed        = "closed"
)

type BillingPeriod struct {
	ID             int64      `json:"id"`
	SubscriptionID int64      `json:"subscription_id"`
	StartsOn       time.Time  `json:"starts_on"`
	EndsOn         time.Time  `json:"ends_on"`
	Status         string     `json:"status"`
	ClosedAt       *time.Time `json:"closed_at"`
	PeriodKind     string     `json:"period_kind" db:",default"`
	PeriodNumber   int        `json:"period_number" db:",default"`
	RuleSnapshot   *JSON      `json:"rule_snapshot,omitempty"`
	IdempotencyKey *string    `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Subscription *Subscription `json:"subscription,omitzero" model:"belongs_to"`
}
