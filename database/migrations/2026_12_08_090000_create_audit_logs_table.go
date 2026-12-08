package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("action")
		table.String("auditable_type")
		table.BigInteger("auditable_id")
		table.JSON("details").Nullable()
		table.String("ip").Nullable()
		table.Timestamps()

		table.Index("auditable_type", "auditable_id")
	})
}
