package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCouponsTable(ctx context.Context) error {
	return schema.Create(ctx, "coupons", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("organization_membership_id").References("organization_memberships").CascadeOnDelete()
		table.ForeignID("benefit_id").References("benefits").CascadeOnDelete()
		table.Text("code_encrypted")
		table.String("code_hash").Unique()
		table.String("status").Default("generated")
		table.Timestamp("generated_at")
		table.Timestamp("expires_at")
		table.Timestamp("used_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamps()

		table.Index("organization_membership_id", "status")
		table.Index("benefit_id", "status")
	})
}
