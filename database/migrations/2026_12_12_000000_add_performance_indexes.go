package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPerformanceIndexes agrega índices a las columnas que se filtran y ordenan
// con frecuencia: resolución de tenant por usuario, catálogo de beneficios,
// expiración de cupones, reportes de canjes y facturación.
func addPerformanceIndexes(ctx context.Context) error {
	if err := schema.Alter(ctx, "user_roles", func(table *schema.Blueprint) {
		table.Index("user_id")
		table.Index("merchant_id")
		table.Index("organization_id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "benefits", func(table *schema.Blueprint) {
		table.Index("status", "category_id")
		table.Index("merchant_id", "status")
		table.Index("status", "created_at")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "coupons", func(table *schema.Blueprint) {
		table.Index("status", "expires_at")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "redemptions", func(table *schema.Blueprint) {
		table.Index("merchant_branch_id")
		table.Index("redeemed_at")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "billing_records", func(table *schema.Blueprint) {
		table.Index("billing_period_id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.Index("billing_record_id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "organization_memberships", func(table *schema.Blueprint) {
		table.Index("email")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.Index("created_at")
	})
}
