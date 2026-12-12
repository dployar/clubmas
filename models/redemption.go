package models

import (
	"time"
	"uuid"
)

type Redemption struct {
	ID               int64     `json:"id"`
	CouponID         uuid.UUID `json:"coupon_id"`
	MerchantBranchID int64     `json:"merchant_branch_id"`
	RedeemedBy       int64     `json:"redeemed_by"`
	RedeemedAt       time.Time `json:"redeemed_at"`
	AmountSaved      int64     `json:"amount_saved"`
	AmountCharged    int64     `json:"amount_charged"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Coupon         *Coupon         `json:"coupon,omitzero" model:"belongs_to"`
	MerchantBranch *MerchantBranch `json:"merchant_branch,omitzero" model:"belongs_to"`
	Operator       *User           `json:"operator,omitzero" model:"belongs_to,foreign_key=redeemed_by"`
}
