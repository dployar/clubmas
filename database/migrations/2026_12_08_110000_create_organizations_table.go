package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrganizationsTable(ctx context.Context) error {
	return schema.Create(ctx, "organizations", func(table *schema.Blueprint) {
		table.ID()
		table.String("kind")
		table.String("trade_name")
		table.String("legal_name")
		table.String("tax_id")
		table.String("contact_name")
		table.String("email").Unique()
		table.String("phone")
		table.String("status").Default("pending")
		table.Integer("approximate_beneficiaries").Nullable()
		table.String("enrollment_token").Unique()
		table.Timestamps()
	})
}
