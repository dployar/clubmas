package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// extendCommercialBillingLifecycle adds contracted capacity, typed billing
// rules, annual complements, payment reconciliation, lifecycle events,
// adjustments and accounting exports.
func extendCommercialBillingLifecycle(ctx context.Context) error {
	if err := schema.Create(ctx, "billing_rule_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("rule_key").Length(80)
		table.String("status").Length(16).Default("pending")
		table.BigInteger("integer_value").Nullable()
		table.String("text_value").Length(120).Nullable()
		table.Boolean("boolean_value").Nullable()
		table.String("approved_by").Length(120).Nullable()
		table.Timestamp("approved_at").Nullable()
		table.String("source_ref").Length(255).Nullable()
		table.Timestamp("effective_from")
		table.Timestamp("effective_until").Nullable()
		table.Timestamps()
		table.Unique("rule_key", "effective_from")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "capacity_changes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("subscription_id").References("subscriptions").CascadeOnDelete()
		table.ForeignID("organization_id").References("organizations").CascadeOnDelete()
		table.String("event_type").Length(32)
		table.Integer("delta")
		table.Integer("capacity_after")
		table.Timestamp("effective_on")
		table.Timestamp("applied_at").Nullable()
		table.ForeignID("authorized_by").Nullable().References("users").NullOnDelete()
		table.String("reason").Length(255).Nullable()
		table.BigInteger("billing_record_id").Nullable()
		table.String("idempotency_key").Length(100).Nullable()
		table.Timestamps()
		table.Index("organization_id", "created_at")
		table.Index("subscription_id", "event_type")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "subscription_lifecycle_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("subscription_id").References("subscriptions").CascadeOnDelete()
		table.ForeignID("organization_id").References("organizations").CascadeOnDelete()
		table.String("event_type").Length(48)
		table.Timestamp("occurred_at").UseCurrent()
		table.Timestamp("effective_on").Nullable()
		table.ForeignID("actor_user_id").Nullable().References("users").NullOnDelete()
		table.String("reason").Length(255).Nullable()
		table.JSONB("metadata").Nullable()
		table.String("idempotency_key").Length(80).Nullable()
		table.Timestamps()
		table.Index("subscription_id", "occurred_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "billing_adjustments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("billing_record_id").References("billing_records").CascadeOnDelete()
		table.ForeignID("organization_id").References("organizations").CascadeOnDelete()
		table.String("kind").Length(16)
		table.BigInteger("net_amount")
		table.BigInteger("tax_amount").Default(0)
		table.BigInteger("total_amount")
		table.String("reason").Length(255)
		table.ForeignID("approved_by").References("users").RestrictOnDelete()
		table.String("idempotency_key").Length(80).Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "billing_exports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("requested_by").References("users").RestrictOnDelete()
		table.ForeignID("organization_id").References("organizations").CascadeOnDelete()
		table.JSONB("filters")
		table.Char("sha256").Length(64)
		table.Integer("row_count")
		table.Char("download_token_hash").Length(64)
		table.Timestamp("expires_at")
		table.Timestamp("downloaded_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.String("billing_anchor").Length(24).Default("contract_anniversary")
		table.Timestamp("contract_started_on").Nullable()
		table.Timestamp("contract_ends_on").Nullable()
		table.Integer("additional_capacity").Default(0)
		table.Integer("scheduled_additional_capacity").Nullable()
		table.Timestamp("scheduled_capacity_effective_on").Nullable()
		table.Timestamp("cancellation_requested_at").Nullable()
		table.Timestamp("cancellation_effective_on").Nullable()
		table.String("renewal_mode").Length(24).Default("express_only")
		table.Boolean("trial_consumed").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "billing_periods", func(table *schema.Blueprint) {
		table.String("period_kind").Length(24).Default("monthly")
		table.Integer("period_number").Default(1)
		table.JSONB("rule_snapshot").Nullable()
		table.String("idempotency_key").Length(80).Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "billing_records", func(table *schema.Blueprint) {
		table.BigInteger("net_amount").Default(0)
		table.BigInteger("tax_amount").Default(0)
		table.BigInteger("total_amount").Default(0)
		table.String("currency").Length(8).Default("PYG")
		table.BigInteger("discount_amount").Default(0)
		table.JSONB("rule_snapshot").Nullable()
		table.String("record_kind").Length(24).Default("regular")
		table.BigInteger("source_record_id").Nullable()
		table.String("fiscal_document_status").Length(32).Default("not_applicable_internal")
		table.String("idempotency_key").Length(80).Nullable()
		table.Timestamp("due_on").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.String("idempotency_key").Length(80).Nullable()
		table.String("status").Length(16).Default("registered")
		table.BigInteger("reconciled_by").Nullable()
		table.Timestamp("reconciled_at").Nullable()
		table.Timestamp("reversed_at").Nullable()
		table.String("reversal_reason").Length(255).Nullable()
	}); err != nil {
		return err
	}

	// Backfill legacy billing records before enforcing total = net + tax.
	if _, err := db.Exec(ctx, `UPDATE billing_records
		SET net_amount = amount, total_amount = amount
		WHERE net_amount = 0 AND total_amount = 0 AND amount <> 0`); err != nil {
		return err
	}

	statements := []string{
		`CREATE UNIQUE INDEX IF NOT EXISTS billing_rule_settings_effective_unique ON billing_rule_settings (rule_key, effective_from)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS billing_periods_idempotency_unique ON billing_periods (idempotency_key) WHERE idempotency_key IS NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS billing_records_idempotency_unique ON billing_records (idempotency_key) WHERE idempotency_key IS NOT NULL`,
		`ALTER TABLE billing_records DROP CONSTRAINT IF EXISTS billing_records_billing_period_id_unique`,
		`CREATE UNIQUE INDEX IF NOT EXISTS billing_records_regular_period_unique ON billing_records (billing_period_id) WHERE record_kind = 'regular'`,
		`CREATE UNIQUE INDEX IF NOT EXISTS payments_idempotency_unique ON payments (idempotency_key) WHERE idempotency_key IS NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS payments_reference_unique ON payments (billing_record_id, reference) WHERE reference IS NOT NULL AND status <> 'reversed'`,
		`CREATE UNIQUE INDEX IF NOT EXISTS capacity_changes_idempotency_unique ON capacity_changes (idempotency_key) WHERE idempotency_key IS NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS lifecycle_events_idempotency_unique ON subscription_lifecycle_events (idempotency_key) WHERE idempotency_key IS NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS billing_adjustments_idempotency_unique ON billing_adjustments (idempotency_key) WHERE idempotency_key IS NOT NULL`,
		`ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_capacity_check CHECK (additional_capacity >= 0 AND (scheduled_additional_capacity IS NULL OR scheduled_additional_capacity >= 0))`,
		`ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_anchor_check CHECK (billing_anchor IN ('day_1', 'contract_anniversary'))`,
		`ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_renewal_check CHECK (renewal_mode IN ('express_only', 'express_renewal'))`,
		`ALTER TABLE billing_periods ADD CONSTRAINT billing_periods_range_check CHECK (starts_on <= ends_on)`,
		`ALTER TABLE billing_records ADD CONSTRAINT billing_records_amounts_check CHECK (net_amount >= 0 AND tax_amount >= 0 AND total_amount >= 0 AND discount_amount >= 0 AND total_amount = net_amount + tax_amount)`,
		`ALTER TABLE billing_records ADD CONSTRAINT billing_records_currency_check CHECK (currency = 'PYG')`,
		`ALTER TABLE billing_records ADD CONSTRAINT billing_records_kind_check CHECK (record_kind IN ('regular', 'annual_complement', 'adjustment'))`,
		`ALTER TABLE billing_records ADD CONSTRAINT billing_records_fiscal_check CHECK (fiscal_document_status IN ('not_applicable_internal', 'pending_sifen', 'issued'))`,
		`ALTER TABLE billing_records ADD CONSTRAINT billing_records_internal_check CHECK (NOT is_internal OR fiscal_document_status = 'not_applicable_internal')`,
		`ALTER TABLE payments ADD CONSTRAINT payments_amount_check CHECK (amount > 0)`,
		`ALTER TABLE payments ADD CONSTRAINT payments_status_check CHECK (status IN ('registered', 'reconciled', 'reversed'))`,
		`ALTER TABLE billing_rule_settings ADD CONSTRAINT billing_rule_status_check CHECK (status IN ('approved', 'pending'))`,
		`ALTER TABLE capacity_changes ADD CONSTRAINT capacity_changes_after_check CHECK (capacity_after >= 0)`,
		`ALTER TABLE capacity_changes ADD CONSTRAINT capacity_changes_event_check CHECK (event_type IN ('expansion', 'reduction_scheduled', 'reduction_applied', 'replacement', 'assignment'))`,
		`ALTER TABLE billing_adjustments ADD CONSTRAINT billing_adjustments_amounts_check CHECK (net_amount >= 0 AND tax_amount >= 0 AND total_amount >= 0 AND total_amount = net_amount + tax_amount)`,
		`ALTER TABLE billing_adjustments ADD CONSTRAINT billing_adjustments_kind_check CHECK (kind IN ('credit', 'debit', 'correction'))`,
		`ALTER TABLE billing_adjustments ADD CONSTRAINT billing_adjustments_record_fk FOREIGN KEY (billing_record_id) REFERENCES billing_records(id) ON DELETE CASCADE`,
		`ALTER TABLE billing_records ADD CONSTRAINT billing_records_source_fk FOREIGN KEY (source_record_id) REFERENCES billing_records(id) ON DELETE SET NULL`,
		`ALTER TABLE capacity_changes ADD CONSTRAINT capacity_changes_record_fk FOREIGN KEY (billing_record_id) REFERENCES billing_records(id) ON DELETE SET NULL`,
		`ALTER TABLE payments ADD CONSTRAINT payments_reconciled_by_fk FOREIGN KEY (reconciled_by) REFERENCES users(id) ON DELETE SET NULL`,

		// Periods cannot overlap for the same subscription.
		`CREATE OR REPLACE FUNCTION billing_periods_no_overlap() RETURNS trigger AS $$
		BEGIN
			IF EXISTS (
				SELECT 1 FROM billing_periods
				WHERE subscription_id = NEW.subscription_id
				  AND id <> COALESCE(NEW.id, 0)
				  AND NEW.starts_on <= ends_on
				  AND NEW.ends_on >= starts_on
			) THEN
				RAISE EXCEPTION 'los períodos de facturación no pueden solaparse';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS billing_periods_no_overlap_trigger ON billing_periods`,
		`CREATE TRIGGER billing_periods_no_overlap_trigger
			BEFORE INSERT OR UPDATE ON billing_periods
			FOR EACH ROW EXECUTE FUNCTION billing_periods_no_overlap()`,

		// Issued records are immutable; no physical deletes from the application.
		`CREATE OR REPLACE FUNCTION billing_record_protect() RETURNS trigger AS $$
		BEGIN
			IF TG_OP = 'DELETE' THEN
				RAISE EXCEPTION 'los registros de facturación no son eliminables desde la aplicación';
			END IF;
			IF OLD.status = 'issued' THEN
				RAISE EXCEPTION 'un registro emitido no puede modificarse; use un ajuste';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS billing_record_protect_trigger ON billing_records`,
		`CREATE TRIGGER billing_record_protect_trigger
			BEFORE UPDATE OR DELETE ON billing_records
			FOR EACH ROW EXECUTE FUNCTION billing_record_protect()`,

		`CREATE OR REPLACE FUNCTION billing_adjustment_protect() RETURNS trigger AS $$
		BEGIN
			RAISE EXCEPTION 'los ajustes de facturación son inmutables';
		END;
		$$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS billing_adjustment_protect_trigger ON billing_adjustments`,
		`CREATE TRIGGER billing_adjustment_protect_trigger
			BEFORE UPDATE OR DELETE ON billing_adjustments
			FOR EACH ROW EXECUTE FUNCTION billing_adjustment_protect()`,

		`CREATE OR REPLACE FUNCTION lifecycle_event_append_only() RETURNS trigger AS $$
		BEGIN
			RAISE EXCEPTION 'los eventos del ciclo de suscripción son append-only';
		END;
		$$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS lifecycle_event_append_only_trigger ON subscription_lifecycle_events`,
		`CREATE TRIGGER lifecycle_event_append_only_trigger
			BEFORE UPDATE OR DELETE ON subscription_lifecycle_events
			FOR EACH ROW EXECUTE FUNCTION lifecycle_event_append_only()`,

		`CREATE OR REPLACE FUNCTION payment_no_delete() RETURNS trigger AS $$
		BEGIN
			RAISE EXCEPTION 'los pagos no se eliminan; registre una reversión';
		END;
		$$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS payment_no_delete_trigger ON payments`,
		`CREATE TRIGGER payment_no_delete_trigger
			BEFORE DELETE ON payments
			FOR EACH ROW EXECUTE FUNCTION payment_no_delete()`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
