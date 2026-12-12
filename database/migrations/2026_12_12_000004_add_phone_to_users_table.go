package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPhoneToUsersTable agrega el WhatsApp opcional del empleado.
func addPhoneToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("phone").Nullable()
	})
}
