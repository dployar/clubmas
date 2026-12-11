package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommercialLeadsTable(ctx context.Context) error {
	return schema.Create(ctx, "commercial_leads", func(table *schema.Blueprint) {
		table.ID()
		table.String("kind")
		table.String("trade_name")
		table.String("legal_name")
		table.String("tax_id")
		table.String("contact_name")
		table.String("email").Index()
		table.String("phone")
		table.Integer("approximate_beneficiaries").Nullable()
		table.String("program_kind").Nullable()
		table.Text("message").Nullable()
		table.String("status").Default("new")
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Text("rejection_reason").Nullable()
		table.ForeignID("organization_id").Nullable().References("organizations").NullOnDelete()
		table.Timestamps()

		table.Index("status", "created_at")
	})
}
