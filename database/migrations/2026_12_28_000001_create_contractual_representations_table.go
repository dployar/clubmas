package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createContractualRepresentationsTable separa la administración operativa de
// la representación contractual explícita, con historial y revocación.
func createContractualRepresentationsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "contractual_representations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("organization_id").Nullable().References("organizations").CascadeOnDelete()
		table.ForeignID("merchant_id").Nullable().References("merchants").CascadeOnDelete()
		table.String("scope").Length(80).Default("contractual")
		table.ForeignID("granted_by").References("users").RestrictOnDelete()
		table.Timestamp("granted_at")
		table.ForeignID("revoked_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("revoked_at").Nullable()
		table.String("revocation_reason").Length(255).Nullable()
		table.String("reason").Length(255).Nullable()
		table.Timestamps()
		table.Index("user_id", "organization_id", "scope")
		table.Index("user_id", "merchant_id", "scope")
	}); err != nil {
		return err
	}
	statements := []string{
		`ALTER TABLE contractual_representations ADD CONSTRAINT contractual_representations_tenant_check
			CHECK ((organization_id IS NOT NULL AND merchant_id IS NULL) OR (organization_id IS NULL AND merchant_id IS NOT NULL))`,
		`ALTER TABLE contractual_representations ADD CONSTRAINT contractual_representations_revocation_check
			CHECK ((revoked_at IS NULL AND revoked_by IS NULL) OR (revoked_at IS NOT NULL AND revoked_by IS NOT NULL))`,
		`CREATE UNIQUE INDEX IF NOT EXISTS contractual_representations_active_unique
			ON contractual_representations (user_id, COALESCE(organization_id, 0), COALESCE(merchant_id, 0), scope)
			WHERE revoked_at IS NULL`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
