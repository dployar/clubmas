package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPricingPlansTable(ctx context.Context) error {
	return schema.Create(ctx, "pricing_plans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Nullable().References("organizations").CascadeOnDelete()
		table.String("benefit_program_kind").Nullable()
		table.BigInteger("price_per_member")
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.Timestamps()

		table.Index("organization_id", "benefit_program_kind")
	})
}
