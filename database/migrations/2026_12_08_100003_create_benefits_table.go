package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBenefitsTable(ctx context.Context) error {
	return schema.Create(ctx, "benefits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("merchant_id").References("merchants").CascadeOnDelete()
		table.ForeignID("category_id").References("categories").RestrictOnDelete()
		table.String("title")
		table.Text("description")
		table.String("type")
		table.BigInteger("regular_price").Nullable()
		table.BigInteger("discount_value").Nullable()
		table.BigInteger("preferred_price").Nullable()
		table.Text("conditions")
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.JSON("weekly_schedule").Nullable()
		table.Integer("coupon_valid_hours").Default(48)
		table.Integer("max_redemptions_per_member").Nullable()
		table.Integer("max_redemptions_per_day").Nullable()
		table.Integer("stock").Nullable()
		table.Boolean("no_accumulation").Default(false)
		table.Boolean("is_featured").Default(false)
		table.String("status").Default("draft")
		table.ForeignID("approved_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("approved_at").Nullable()
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.Timestamps()
	})
}
