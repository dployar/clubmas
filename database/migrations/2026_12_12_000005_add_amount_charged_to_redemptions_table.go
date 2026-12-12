package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addAmountChargedToRedemptionsTable guarda el precio final cobrado en el canje.
func addAmountChargedToRedemptionsTable(ctx context.Context) error {
	return schema.Alter(ctx, "redemptions", func(table *schema.Blueprint) {
		table.BigInteger("amount_charged").Default(0)
	})
}
