package unit_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestPilotSchemaHasBillingConstraints(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	columns := map[string][]string{
		"subscriptions":   {"accepted_price_per_member", "billing_starts_on"},
		"billing_records": {"line_items", "status", "confirmed_by", "confirmed_at", "review_note"},
		"payments":        {"reference"},
	}

	for table, expected := range columns {
		rows, err := db.Select[struct {
			Name string `db:"column_name"`
		}](ctx, `select column_name from information_schema.columns where table_name = ?`, table)
		if err != nil {
			t.Fatal(err)
		}

		found := make(map[string]bool, len(rows))
		for _, row := range rows {
			found[row.Name] = true
		}

		for _, column := range expected {
			if !found[column] {
				t.Fatalf("falta la columna %s.%s", table, column)
			}
		}
	}

	defaults, err := db.SelectOne[string](ctx, `
		select column_default from information_schema.columns
		where table_name = 'billing_records' and column_name = 'status'`)
	if err != nil {
		t.Fatal(err)
	}
	if defaults != "'issued'::character varying" && defaults != "issued" {
		t.Fatalf("default de billing_records.status = %q, se esperaba issued", defaults)
	}

	unique, err := db.SelectOne[int64](ctx, `
		select count(*) from pg_indexes
		where tablename = 'billing_records' and indexdef ilike '%unique%' and indexdef ilike '%billing_period_id%'`)
	if err != nil {
		t.Fatal(err)
	}
	if unique < 1 {
		t.Fatalf("índices únicos por período = %d, se esperaba al menos 1", unique)
	}
	regularUnique, err := db.SelectOne[int64](ctx, `
		select count(*) from pg_indexes
		where tablename = 'billing_records' and indexname = 'billing_records_regular_period_unique'`)
	if err != nil {
		t.Fatal(err)
	}
	if regularUnique != 1 {
		t.Fatalf("falta índice único parcial de registro regular por período")
	}
}
