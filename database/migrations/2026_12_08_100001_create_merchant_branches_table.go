package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMerchantBranchesTable(ctx context.Context) error {
	return schema.Create(ctx, "merchant_branches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("merchant_id").References("merchants").CascadeOnDelete()
		table.String("name")
		table.String("address")
		table.String("city")
		table.JSON("weekly_schedule").Nullable()
		table.Timestamps()
	})
}
