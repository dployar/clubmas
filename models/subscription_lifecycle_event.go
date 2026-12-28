package models

import "time"

const (
	LifecycleTrialStarted               = "trial_started"
	LifecycleTrialExpired               = "trial_expired"
	LifecycleAccepted                   = "accepted"
	LifecyclePeriodOpened               = "period_opened"
	LifecyclePeriodClosed               = "period_closed"
	LifecycleCancelRequested            = "cancel_requested"
	LifecycleCancellationScheduled      = "cancellation_scheduled"
	LifecycleCancelled                  = "cancelled"
	LifecycleOverdue                    = "overdue"
	LifecycleSuspended                  = "suspended"
	LifecycleReactivated                = "reactivated"
	LifecyclePaymentReconciled          = "payment_reconciled"
	LifecycleAdjustmentCreated          = "adjustment_created"
	LifecycleCapacityExpanded           = "capacity_expanded"
	LifecycleCapacityReductionScheduled = "capacity_reduction_scheduled"
	LifecycleCapacityReductionApplied   = "capacity_reduction_applied"
	LifecycleRenewed                    = "renewed"
)

type SubscriptionLifecycleEvent struct {
	ID             int64      `json:"id"`
	SubscriptionID int64      `json:"subscription_id"`
	OrganizationID int64      `json:"organization_id"`
	EventType      string     `json:"event_type"`
	OccurredAt     time.Time  `json:"occurred_at"`
	EffectiveOn    *time.Time `json:"effective_on,omitempty"`
	ActorUserID    *int64     `json:"actor_user_id,omitempty"`
	Reason         *string    `json:"reason,omitempty"`
	Metadata       *JSON      `json:"metadata,omitempty"`
	IdempotencyKey *string    `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
