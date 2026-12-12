package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addAvatarPublicIDColumns agrega el identificador público del avatar a las
// entidades que lo admiten, según data-model.md.
func addAvatarPublicIDColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("avatar_public_id").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "organizations", func(table *schema.Blueprint) {
		table.String("avatar_public_id").Nullable()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "merchants", func(table *schema.Blueprint) {
		table.String("avatar_public_id").Nullable()
	})
}
