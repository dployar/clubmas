package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMerchantsTable(ctx context.Context) error {
	return schema.Create(ctx, "merchants", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.String("logo_path").Nullable()
		table.Text("description")
		table.String("contact_phone").Nullable()
		table.String("contact_email").Nullable()
		table.String("status").Default("active")
		table.Timestamps()
	})
}
