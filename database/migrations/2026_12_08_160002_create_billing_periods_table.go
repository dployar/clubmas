package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBillingPeriodsTable(ctx context.Context) error {
	return schema.Create(ctx, "billing_periods", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("subscription_id").References("subscriptions").CascadeOnDelete()
		table.Date("starts_on")
		table.Date("ends_on")
		table.String("status").Default("open")
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()

		table.Unique("subscription_id", "starts_on")
	})
}
