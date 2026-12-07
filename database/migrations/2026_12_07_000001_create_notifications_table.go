package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Nullable()
		table.String("recipient_email")
		table.String("kind")
		table.String("subject")
		table.Timestamp("sent_at").Nullable()
		table.Timestamps()
	})
}
