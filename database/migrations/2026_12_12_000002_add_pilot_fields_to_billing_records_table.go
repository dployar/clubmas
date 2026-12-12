package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addPilotFieldsToBillingRecordsTable agrega el desglose por programa, el estado
// del registro y los datos de confirmación manual de cierres atrasados.
func addPilotFieldsToBillingRecordsTable(ctx context.Context) error {
	duplicated, err := db.SelectOne[int64](ctx, `
		select count(*) from (
			select billing_period_id from billing_records group by billing_period_id having count(*) > 1
		) duplicated`)
	if err != nil {
		return err
	}
	if duplicated > 0 {
		return fmt.Errorf("billing_records tiene %d períodos con más de un registro; revisá los duplicados antes de migrar", duplicated)
	}

	if err := schema.Alter(ctx, "billing_records", func(table *schema.Blueprint) {
		table.JSONB("line_items").Nullable()
		table.String("status").Default("issued")
		table.ForeignID("confirmed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("confirmed_at").Nullable()
		table.String("review_note").Nullable()
	}); err != nil {
		return err
	}

	// Los registros existentes conservan su importe en una línea legacy.
	if _, err := db.Table("billing_records").WhereNull("line_items").Update(ctx, db.Values{
		"line_items": db.Raw(`jsonb_build_array(jsonb_build_object(
			'benefit_program_id', null,
			'kind', '',
			'billable_members', billable_members,
			'price_per_member', price_per_member,
			'subtotal', amount))`),
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "billing_records", func(table *schema.Blueprint) {
		table.Unique("billing_period_id")
	})
}
