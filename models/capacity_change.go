package models

import "time"

const (
	CapacityEventExpansion          = "expansion"
	CapacityEventReductionScheduled = "reduction_scheduled"
	CapacityEventReductionApplied   = "reduction_applied"
	CapacityEventReplacement        = "replacement"
	CapacityEventAssignment         = "assignment"
)

type CapacityChange struct {
	ID              int64      `json:"id"`
	SubscriptionID  int64      `json:"subscription_id"`
	OrganizationID  int64      `json:"organization_id"`
	EventType       string     `json:"event_type"`
	Delta           int        `json:"delta"`
	CapacityAfter   int        `json:"capacity_after"`
	EffectiveOn     time.Time  `json:"effective_on"`
	AppliedAt       *time.Time `json:"applied_at,omitempty"`
	AuthorizedBy    *int64     `json:"authorized_by,omitempty"`
	Reason          *string    `json:"reason,omitempty"`
	BillingRecordID *int64     `json:"billing_record_id,omitempty"`
	IdempotencyKey  *string    `json:"idempotency_key,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
