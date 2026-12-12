package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addReferenceToPaymentsTable conserva la referencia de la transferencia.
func addReferenceToPaymentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.String("reference").Nullable()
	})
}
