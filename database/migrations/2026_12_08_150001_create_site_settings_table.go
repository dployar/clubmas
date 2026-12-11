package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSiteSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "site_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Unique()
		table.JSON("value")
		table.Timestamps()
	})
}
