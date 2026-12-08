package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("slug").Unique()
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
}
