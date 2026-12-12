package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPilotFieldsToSubscriptionsTable guarda la tarifa acordada y el inicio del
// primer período pago al registrar la aceptación comercial.
func addPilotFieldsToSubscriptionsTable(ctx context.Context) error {
	return schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.BigInteger("accepted_price_per_member").Nullable()
		table.Date("billing_starts_on").Nullable()
	})
}
