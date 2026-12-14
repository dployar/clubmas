package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addTermsSnapshotToBillingRecordsTable congela las condiciones aplicadas en
// cada registro emitido, de modo que un cambio posterior de tarifa no lo altere.
func addTermsSnapshotToBillingRecordsTable(ctx context.Context) error {
	return schema.Alter(ctx, "billing_records", func(table *schema.Blueprint) {
		table.JSONB("terms_snapshot").Nullable()
	})
}
