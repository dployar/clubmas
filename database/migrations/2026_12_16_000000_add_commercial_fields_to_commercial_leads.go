package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCommercialFieldsToCommercialLeads agrega el cargo del contacto, el origen
// de la solicitud y el consentimiento de marketing independiente.
func addCommercialFieldsToCommercialLeads(ctx context.Context) error {
	return schema.Alter(ctx, "commercial_leads", func(table *schema.Blueprint) {
		table.String("position").Nullable()
		table.String("source").Nullable()
		table.Boolean("marketing_consent").Default(false)
	})
}
