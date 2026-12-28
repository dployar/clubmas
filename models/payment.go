package models

import "time"

const (
	PaymentTransfer = "transfer"
	PaymentCash     = "cash"
	PaymentOther    = "other"

	PaymentStatusRegistered = "registered"
	PaymentStatusReconciled = "reconciled"
	PaymentStatusReversed   = "reversed"
)

type Payment struct {
	ID              int64      `json:"id"`
	BillingRecordID int64      `json:"billing_record_id"`
	Amount          int64      `json:"amount"`
	PaidOn          time.Time  `json:"paid_on"`
	Method          string     `json:"method"`
	Reference       *string    `json:"reference"`
	ReceiptPath     *string    `json:"receipt_path"`
	RegisteredBy    int64      `json:"registered_by"`
	IdempotencyKey  *string    `json:"idempotency_key,omitempty"`
	Status          string     `json:"status" db:",default"`
	ReconciledBy    *int64     `json:"reconciled_by,omitempty"`
	ReconciledAt    *time.Time `json:"reconciled_at,omitempty"`
	ReversedAt      *time.Time `json:"reversed_at,omitempty"`
	ReversalReason  *string    `json:"reversal_reason,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	BillingRecord    *BillingRecord `json:"billing_record,omitzero" model:"belongs_to"`
	RegisteredByUser *User          `json:"registered_by_user,omitzero" model:"belongs_to,foreign_key=registered_by"`
}
