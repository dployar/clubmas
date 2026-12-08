package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrganizationMembershipsTable(ctx context.Context) error {
	return schema.Create(ctx, "organization_memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("benefit_program_id").References("benefit_programs").RestrictOnDelete()
		table.ForeignID("organization_id").References("organizations").CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("email")
		table.String("status").Default("pending")
		table.Timestamp("activated_at").Nullable()
		table.Timestamp("suspended_at").Nullable()
		table.Timestamp("deactivated_at").Nullable()
		table.Timestamps()

		table.Unique("organization_id", "email")
		table.Index("organization_id", "status")
	})
}
