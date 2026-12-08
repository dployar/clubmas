package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBenefitBranchTable(ctx context.Context) error {
	return schema.Create(ctx, "benefit_branch", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("benefit_id")
		table.BigInteger("branch_id")
		table.Unique("benefit_id", "branch_id")
	})
}
