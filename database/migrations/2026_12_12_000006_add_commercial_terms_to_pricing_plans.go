package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCommercialTermsToPricingPlansTable convierte cada tarifa en una versión
// completa de las condiciones comerciales. Las tarifas existentes heredan los
// valores iniciales del modelo comercial aprobado.
func addCommercialTermsToPricingPlansTable(ctx context.Context) error {
	return schema.Alter(ctx, "pricing_plans", func(table *schema.Blueprint) {
		table.BigInteger("minimum_fee").Default(150000)
		table.Integer("included_members").Default(15)
		table.Integer("annual_discount_percent").Default(10)
		table.Integer("protection_months").Default(12)
		table.String("currency").Default("PYG")
		table.String("notes").Length(500).Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
	})
}
