package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFavoritesTable(ctx context.Context) error {
	return schema.Create(ctx, "favorites", func(table *schema.Blueprint) {
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("benefit_id").References("benefits").CascadeOnDelete()

		table.Primary("user_id", "benefit_id")
	})
}
