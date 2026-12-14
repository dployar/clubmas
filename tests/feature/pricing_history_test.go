package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHistoryShowsVersionsAndAuditsChanges(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	acting := client.ActingAs(&admin)

	first := pricingPlanValues(150000, 15, 10000, "2026-12-01")
	first.Set("notes", "Tarifa inicial")
	acting.Post("/admin/pricing", first).AssertRedirect("/admin/subscriptions")

	second := pricingPlanValues(180000, 15, 12000, "2027-01-01")
	second.Set("notes", "Ajuste por inflación")
	acting.Post("/admin/pricing", second).AssertRedirect("/admin/subscriptions")

	acting.Get("/admin/pricing/history").
		AssertOK().
		AssertInertia("Admin/Subscriptions/History")

	logs, err := model.Query[models.AuditLog]().
		WhereEq("action", "pricing.version_created").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 {
		t.Fatalf("auditorías = %d, se esperaban 2", len(logs))
	}

	details := logs[1].Details
	if details["motivo"] != "Ajuste por inflación" {
		t.Fatalf("la auditoría debe conservar el motivo: %+v", details)
	}
	previous, ok := details["anterior"].(map[string]any)
	if !ok {
		t.Fatalf("la auditoría debe conservar los valores anteriores: %+v", details)
	}
	if previous["minimum_fee"] != float64(150000) && previous["minimum_fee"] != int64(150000) && previous["minimum_fee"] != 150000 {
		t.Fatalf("valores anteriores inesperados: %+v", previous)
	}
	if logs[1].UserID == nil || *logs[1].UserID != admin.ID {
		t.Fatal("la auditoría debe conservar el autor")
	}
}
