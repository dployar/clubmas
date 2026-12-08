package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addOrganizationForeignKeysToInvitationsTable(ctx context.Context) error {
	return schema.Alter(ctx, "invitations", func(table *schema.Blueprint) {
		table.Foreign("organization_id").References("organizations").CascadeOnDelete()
		table.Foreign("benefit_program_id").References("benefit_programs").CascadeOnDelete()
	})
}
