package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBenefitProgramsTable(ctx context.Context) error {
	return schema.Create(ctx, "benefit_programs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").References("organizations").CascadeOnDelete()
		table.String("kind")
		table.String("name")
		table.Timestamps()
	})
}
