package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("billing_record_id").References("billing_records").CascadeOnDelete()
		table.BigInteger("amount")
		table.Date("paid_on")
		table.String("method")
		table.String("receipt_path").Nullable()
		table.ForeignID("registered_by").References("users").RestrictOnDelete()
		table.Timestamps()
	})
}
