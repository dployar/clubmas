package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/benefits"
	"app/tests"
)

func TestPendingBenefitsAreNotAvailableUntilApproved(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	merchant, category := createCatalogBase(t, client)

	now := date.Now(client.Context())
	regular := int64(80000)
	discount := int64(10)
	benefit := models.Benefit{
		MerchantID:       merchant.ID,
		CategoryID:       category.ID,
		Title:            "Ducha y aspirado",
		Description:      "Lavado completo",
		Type:             models.BenefitPercentage,
		RegularPrice:     &regular,
		DiscountValue:    &discount,
		Conditions:       "Sujeto a aprobación",
		StartsAt:         now,
		EndsAt:           now.Add(time.Hour),
		CouponValidHours: 48,
		Status:           models.BenefitPendingApproval,
		CreatedBy:        admin.ID,
	}
	if err := model.Create(client.Context(), &benefit); err != nil {
		t.Fatal(err)
	}

	if benefits.IsAvailable(&benefit, true, now) {
		t.Fatal("un beneficio pendiente no debe estar disponible")
	}

	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/beneficios/%d/aprobar", benefit.ID), nil).
		AssertRedirect(fmt.Sprintf("/admin/beneficios/%d", benefit.ID))

	fresh, err := model.Fresh(client.Context(), &benefit)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.BenefitPublished {
		t.Fatalf("estado = %q, se esperaba published", fresh.Status)
	}
	if fresh.ApprovedBy == nil || *fresh.ApprovedBy != admin.ID {
		t.Fatal("el beneficio aprobado debe registrar al superadministrador")
	}
	if fresh.ApprovedAt == nil {
		t.Fatal("el beneficio aprobado debe registrar la fecha de aprobación")
	}
	if !benefits.IsAvailable(&fresh, true, now) {
		t.Fatal("el beneficio aprobado debe estar disponible")
	}

	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/beneficios/%d/suspender", benefit.ID), nil).
		AssertRedirect(fmt.Sprintf("/admin/beneficios/%d", benefit.ID))

	suspended, err := model.Fresh(client.Context(), &benefit)
	if err != nil {
		t.Fatal(err)
	}
	if suspended.Status != models.BenefitSuspended {
		t.Fatalf("estado = %q, se esperaba suspended", suspended.Status)
	}
	if benefits.IsAvailable(&suspended, true, now) {
		t.Fatal("un beneficio suspendido no debe estar disponible")
	}
}

func TestBenefitSavings(t *testing.T) {
	regular := int64(80000)
	discount := int64(10)
	preferred := int64(72000)

	percentage := models.Benefit{Type: models.BenefitPercentage, RegularPrice: &regular, DiscountValue: &discount}
	if got := benefits.Savings(percentage); got != 8000 {
		t.Fatalf("ahorro porcentual = %d, se esperaba 8000", got)
	}

	preferredPrice := models.Benefit{Type: models.BenefitPreferredPrice, RegularPrice: &regular, PreferredPrice: &preferred}
	if got := benefits.Savings(preferredPrice); got != 8000 {
		t.Fatalf("ahorro preferencial = %d, se esperaba 8000", got)
	}
}

func createCatalogBase(t *testing.T, client *laraveltest.Client) (models.Merchant, models.Category) {
	t.Helper()

	merchant := models.Merchant{Name: "Lavadero", Slug: "lavadero", Description: "Demo", Status: models.MerchantActive}
	if err := model.Create(client.Context(), &merchant); err != nil {
		t.Fatal(err)
	}

	category := models.Category{Name: "Automotor", Slug: "automotor"}
	if err := model.Create(client.Context(), &category); err != nil {
		t.Fatal(err)
	}

	return merchant, category
}
