package models

import "time"

type BillingRecord struct {
	ID              int64     `json:"id"`
	BillingPeriodID int64     `json:"billing_period_id"`
	BillableMembers int       `json:"billable_members"`
	PricePerMember  int64     `json:"price_per_member"`
	Amount          int64     `json:"amount"`
	IsInternal      bool      `json:"is_internal"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	BillingPeriod *BillingPeriod `json:"billing_period,omitzero" model:"belongs_to"`
	Payments      []Payment      `json:"payments,omitzero" model:"has_many"`
}
