package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLegalAcceptanceTables(ctx context.Context) error {
	if err := schema.Create(ctx, "legal_document_versions", func(table *schema.Blueprint) {
		table.ID()
		table.String("document_id").Length(32)
		table.String("slug").Length(80)
		table.String("version").Length(40)
		table.Char("sha256").Length(64)
		table.Text("presented_text")
		table.String("language").Length(8).Default("es")
		table.JSONB("contractual_context").Nullable()
		table.String("source_file").Length(255).Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamp("effective_from")
		table.Timestamp("effective_until").Nullable()
		table.String("change_classification").Length(16)
		table.Boolean("approved").Default(false)
		table.String("approved_by").Length(120).Nullable()
		table.Timestamp("approved_at").Nullable()
		table.Timestamps()
		table.Unique("document_id", "version")
		table.Index("document_id", "effective_from")
		table.Index("slug", "approved", "effective_from")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "legal_acceptance_events", func(table *schema.Blueprint) {
		table.ID()
		table.String("event_type").Length(48)
		table.ForeignID("document_version_id").References("legal_document_versions").CascadeOnDelete()
		table.BigInteger("actor_user_id").Nullable()
		table.String("anonymous_ref").Length(64).Nullable()
		table.BigInteger("organization_id").Nullable()
		table.BigInteger("merchant_id").Nullable()
		table.String("role_at_event").Length(40).Nullable()
		table.String("representation_capacity").Length(40).Nullable()
		table.Timestamp("occurred_at").UseCurrent()
		table.Char("presented_text_sha256").Length(64)
		table.String("idempotency_key").Length(80).Nullable()
		table.String("consent_scope").Length(80).Nullable()
		table.String("acceptance_method").Length(40)
		table.String("evidence_ref").Length(255)
		table.BigInteger("supersedes_id").Nullable()
		table.String("ip_truncated").Length(64).Nullable()
		table.String("ua_family").Length(64).Nullable()
		table.Char("integrity_hash").Length(64)
		table.Timestamp("retention_until").Nullable()
		table.Timestamp("anonymized_at").Nullable()
		table.Timestamps()
		table.Index("organization_id", "event_type", "occurred_at")
		table.Index("merchant_id", "event_type", "occurred_at")
		table.Index("document_version_id", "occurred_at")
		table.Index("supersedes_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "evidence_exports", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("requested_by")
		table.BigInteger("organization_id").Nullable()
		table.BigInteger("merchant_id").Nullable()
		table.JSONB("filters")
		table.Char("sha256").Length(64)
		table.Integer("row_count")
		table.String("download_token").Length(64)
		table.Timestamp("expires_at")
		table.Timestamp("downloaded_at").Nullable()
		table.Timestamps()
		table.Index("requested_by", "created_at")
	}); err != nil {
		return err
	}

	statements := []string{
		`ALTER TABLE legal_document_versions
			ADD CONSTRAINT legal_document_versions_change_check
			CHECK (change_classification IN ('material', 'editorial'))`,
		`ALTER TABLE legal_document_versions
			ADD CONSTRAINT legal_document_versions_sha_check
			CHECK (sha256 ~ '^[0-9a-f]{64}$')`,
		`ALTER TABLE legal_acceptance_events
			ADD CONSTRAINT legal_acceptance_actor_check
			CHECK (actor_user_id IS NOT NULL OR anonymous_ref IS NOT NULL OR anonymized_at IS NOT NULL)`,
		`ALTER TABLE legal_acceptance_events
			ADD CONSTRAINT legal_acceptance_event_type_check
			CHECK (event_type IN (
				'contractual_terms', 'subscription_contract_acceptance',
				'merchant_agreement_acceptance', 'privacy_notice_acknowledgement',
				'specific_processing_consent', 'marketing_consent', 'cookie_consent',
				'consent_withdrawal', 'contractual_reacceptance'))`,
		`ALTER TABLE legal_acceptance_events
			ADD CONSTRAINT legal_acceptance_contract_tenant_check
			CHECK (event_type NOT IN (
				'contractual_terms', 'subscription_contract_acceptance',
				'merchant_agreement_acceptance', 'contractual_reacceptance')
				OR organization_id IS NOT NULL OR merchant_id IS NOT NULL)`,
		`ALTER TABLE legal_acceptance_events
			ADD CONSTRAINT legal_acceptance_hash_check
			CHECK (integrity_hash ~ '^[0-9a-f]{64}$' AND presented_text_sha256 ~ '^[0-9a-f]{64}$')`,
		// Idempotencia de solicitudes: no impide ciclos jurídicos legítimos.
		`CREATE UNIQUE INDEX IF NOT EXISTS legal_acceptance_idempotency_unique
			ON legal_acceptance_events (idempotency_key)
			WHERE idempotency_key IS NOT NULL`,
		// Unicidad parcial para aceptaciones contractuales de la misma versión,
		// incluyendo reaceptaciones, sin bloquear ciclos de consentimiento.
		`CREATE UNIQUE INDEX IF NOT EXISTS legal_acceptance_contractual_unique
			ON legal_acceptance_events (
				event_type, document_version_id,
				COALESCE(actor_user_id, 0), COALESCE(organization_id, 0), COALESCE(merchant_id, 0))
			WHERE event_type IN (
				'contractual_terms', 'subscription_contract_acceptance',
				'merchant_agreement_acceptance', 'contractual_reacceptance')`,
		// Un solo retiro por consentimiento original, incluso bajo concurrencia.
		`CREATE UNIQUE INDEX IF NOT EXISTS legal_acceptance_withdrawal_unique
			ON legal_acceptance_events (supersedes_id)
			WHERE event_type = 'consent_withdrawal' AND supersedes_id IS NOT NULL`,
		// Protección contra alteraciones: los eventos no se eliminan desde la
		// aplicación. El mantenimiento de retención solo puede anonimizar campos
		// personales, preservando integridad, tipo, tenant, versión y timestamp.
		`CREATE OR REPLACE FUNCTION legal_acceptance_event_protect() RETURNS trigger AS $$
		BEGIN
			IF TG_OP = 'DELETE' THEN
				RAISE EXCEPTION 'eventos de aceptación no son eliminables desde la aplicación';
			END IF;
			IF current_setting('legal.acceptance.maintenance', true) IS DISTINCT FROM 'on' THEN
				RAISE EXCEPTION 'eventos de aceptación no son editables desde la aplicación';
			END IF;
			IF NEW.event_type IS DISTINCT FROM OLD.event_type
				OR NEW.document_version_id IS DISTINCT FROM OLD.document_version_id
				OR NEW.organization_id IS DISTINCT FROM OLD.organization_id
				OR NEW.merchant_id IS DISTINCT FROM OLD.merchant_id
				OR NEW.role_at_event IS DISTINCT FROM OLD.role_at_event
				OR NEW.representation_capacity IS DISTINCT FROM OLD.representation_capacity
				OR NEW.occurred_at IS DISTINCT FROM OLD.occurred_at
				OR NEW.presented_text_sha256 IS DISTINCT FROM OLD.presented_text_sha256
				OR NEW.idempotency_key IS DISTINCT FROM OLD.idempotency_key
				OR NEW.consent_scope IS DISTINCT FROM OLD.consent_scope
				OR NEW.acceptance_method IS DISTINCT FROM OLD.acceptance_method
				OR NEW.evidence_ref IS DISTINCT FROM OLD.evidence_ref
				OR NEW.supersedes_id IS DISTINCT FROM OLD.supersedes_id
				OR NEW.integrity_hash IS DISTINCT FROM OLD.integrity_hash THEN
				RAISE EXCEPTION 'mantenimiento solo permite anonimizar campos personales';
			END IF;
			IF NEW.anonymized_at IS NULL THEN
				RAISE EXCEPTION 'mantenimiento requiere marcar anonymized_at';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS legal_acceptance_event_protect_trigger ON legal_acceptance_events`,
		`CREATE TRIGGER legal_acceptance_event_protect_trigger
			BEFORE UPDATE OR DELETE ON legal_acceptance_events
			FOR EACH ROW EXECUTE FUNCTION legal_acceptance_event_protect()`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
