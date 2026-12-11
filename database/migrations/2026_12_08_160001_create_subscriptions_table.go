package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").Unique().References("organizations").CascadeOnDelete()
		table.String("status").Default("pending")
		table.Timestamp("trial_started_at").Nullable()
		table.Timestamp("trial_ends_at").Nullable()
		table.Timestamp("commercial_acceptance_at").Nullable()
		table.ForeignID("accepted_by").Nullable().References("users").NullOnDelete()
		table.Integer("cutoff_day").Default(1)
		table.Timestamps()
	})
}
