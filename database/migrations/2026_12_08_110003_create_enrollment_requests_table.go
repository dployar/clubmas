package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEnrollmentRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "enrollment_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").References("organizations").CascadeOnDelete()
		table.ForeignID("benefit_program_id").References("benefit_programs").RestrictOnDelete()
		table.String("email")
		table.String("name")
		table.String("status").Default("pending")
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.String("rejection_reason").Nullable()
		table.Timestamps()

		table.Index("organization_id", "status")
	})
}
