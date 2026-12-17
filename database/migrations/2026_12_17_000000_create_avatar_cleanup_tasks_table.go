package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAvatarCleanupTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "avatar_cleanup_tasks", func(table *schema.Blueprint) {
		table.ID()
		table.String("public_id").Unique()
		table.String("reason").Default("avatar.cleanup")
		table.Integer("attempts").Default(0)
		table.Text("last_error").Nullable()
		table.Timestamps()
	})
}
