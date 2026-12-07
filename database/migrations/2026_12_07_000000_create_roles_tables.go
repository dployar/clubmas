package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolesTables(ctx context.Context) error {
	err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("label")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("role_id")
		table.BigInteger("permission_id")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id")
		table.BigInteger("role_id")
		table.BigInteger("organization_id").Nullable()
		table.BigInteger("merchant_id").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return nil
}
