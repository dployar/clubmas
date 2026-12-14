package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addTermsAndAnnualPrepaidToSubscriptionsTable guarda el intervalo de
// facturación, el snapshot de condiciones aceptadas, la protección de la
// tarifa contratada y la fecha del pago anual completo.
func addTermsAndAnnualPrepaidToSubscriptionsTable(ctx context.Context) error {
	return schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.String("billing_interval").Default("monthly")
		table.Timestamp("protected_until").Nullable()
		table.JSONB("terms_snapshot").Nullable()
		table.Timestamp("annual_prepaid_at").Nullable()
	})
}
