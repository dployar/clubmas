package models

import "time"

const (
	AdjustmentCredit     = "credit"
	AdjustmentDebit      = "debit"
	AdjustmentCorrection = "correction"
)

type BillingAdjustment struct {
	ID              int64     `json:"id"`
	BillingRecordID int64     `json:"billing_record_id"`
	OrganizationID  int64     `json:"organization_id"`
	Kind            string    `json:"kind"`
	NetAmount       int64     `json:"net_amount"`
	TaxAmount       int64     `json:"tax_amount"`
	TotalAmount     int64     `json:"total_amount"`
	Reason          string    `json:"reason"`
	ApprovedBy      int64     `json:"approved_by"`
	IdempotencyKey  *string   `json:"idempotency_key,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
