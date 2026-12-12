package models

import "time"

const (
	PaymentTransfer = "transfer"
	PaymentCash     = "cash"
	PaymentOther    = "other"
)

type Payment struct {
	ID              int64     `json:"id"`
	BillingRecordID int64     `json:"billing_record_id"`
	Amount          int64     `json:"amount"`
	PaidOn          time.Time `json:"paid_on"`
	Method          string    `json:"method"`
	Reference       *string   `json:"reference"`
	ReceiptPath     *string   `json:"receipt_path"`
	RegisteredBy    int64     `json:"registered_by"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	BillingRecord    *BillingRecord `json:"billing_record,omitzero" model:"belongs_to"`
	RegisteredByUser *User          `json:"registered_by_user,omitzero" model:"belongs_to,foreign_key=registered_by"`
}
