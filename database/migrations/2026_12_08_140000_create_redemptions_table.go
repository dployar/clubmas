package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRedemptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "redemptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("coupon_id").Unique().References("coupons", "id").CascadeOnDelete()
		table.ForeignID("merchant_branch_id").References("merchant_branches").RestrictOnDelete()
		table.ForeignID("redeemed_by").References("users").RestrictOnDelete()
		table.Timestamp("redeemed_at")
		table.BigInteger("amount_saved")
		table.Timestamps()
	})
}
