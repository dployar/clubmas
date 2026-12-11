package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBillingRecordsTable(ctx context.Context) error {
	return schema.Create(ctx, "billing_records", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("billing_period_id").References("billing_periods").CascadeOnDelete()
		table.Integer("billable_members")
		table.BigInteger("price_per_member")
		table.BigInteger("amount")
		table.Boolean("is_internal").Default(true)
		table.Timestamps()
	})
}
