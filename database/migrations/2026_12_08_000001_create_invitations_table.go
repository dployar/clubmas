package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitationsTable(ctx context.Context) error {
	return schema.Create(ctx, "invitations", func(table *schema.Blueprint) {
		table.ID()
		// Las claves foráneas de organizations y benefit_programs se añaden
		// cuando esas tablas existan (fases 4 y 5).
		table.BigInteger("organization_id").Index()
		table.BigInteger("benefit_program_id").Index()
		table.String("email").Index()
		table.String("token").Unique()
		table.ForeignID("invited_by").References("users").RestrictOnDelete()
		table.Timestamp("expires_at")
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()
	})
}
