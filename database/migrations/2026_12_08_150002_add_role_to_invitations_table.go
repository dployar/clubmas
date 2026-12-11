package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleToInvitationsTable(ctx context.Context) error {
	return schema.Alter(ctx, "invitations", func(table *schema.Blueprint) {
		table.String("role").Nullable()
	})
}
