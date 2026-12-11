package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestMerchantCreatedBenefitNeedsApproval(t *testing.T) {
	client := tests.New(t)
	merchant := createMerchant(t, client, "Comercio promotor", models.MerchantActive)
	admin := createMerchantOperator(t, client, merchant, "merchant_admin")
	category := createCategory(t, client, "Promociones")
	branch := createBranch(t, client, merchant, "Asunción")

	form := merchantBenefitForm(category.ID, branch.ID)
	client.ActingAs(&admin).Post("/comercio/beneficios", form).
		AssertRedirect("/comercio/beneficios")

	benefit, err := model.Query[models.Benefit]().
		WhereEq("merchant_id", merchant.ID).
		WhereEq("title", "Promoción del comercio").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if benefit.Status != models.BenefitPendingApproval {
		t.Fatalf("estado = %q, se esperaba pending_approval", benefit.Status)
	}
	if benefit.ApprovedBy != nil || benefit.ApprovedAt != nil {
		t.Fatal("un beneficio nuevo no debe tener aprobación")
	}
}

func TestEditingApprovedMerchantBenefitReturnsToReview(t *testing.T) {
	client := tests.New(t)
	merchant := createMerchant(t, client, "Comercio editor", models.MerchantActive)
	admin := createMerchantOperator(t, client, merchant, "merchant_admin")
	category := createCategory(t, client, "Edición")
	branch := createBranch(t, client, merchant, "Asunción")
	now := date.Now(client.Context())

	benefit := createBenefit(t, client, merchant, category, "Beneficio aprobado", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(24*time.Hour))
	approver := admin.ID
	if err := model.Update(client.Context(), &benefit, db.Values{"approved_by": approver}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Put(fmt.Sprintf("/comercio/beneficios/%d", benefit.ID), merchantBenefitForm(category.ID, branch.ID)).
		AssertRedirect("/comercio/beneficios")

	fresh, err := model.Fresh(client.Context(), &benefit)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.BenefitPendingApproval {
		t.Fatalf("estado = %q, se esperaba pending_approval", fresh.Status)
	}
	if fresh.ApprovedBy != nil {
		t.Fatal("la edición debe limpiar la aprobación anterior")
	}
}

func TestMerchantCannotEditAnotherMerchantsBenefit(t *testing.T) {
	client := tests.New(t)
	merchantA := createMerchant(t, client, "Comercio A", models.MerchantActive)
	adminA := createMerchantOperator(t, client, merchantA, "merchant_admin")
	category := createCategory(t, client, "Aislamiento")

	merchantB := createMerchant(t, client, "Comercio B", models.MerchantActive)
	branchB := createBranch(t, client, merchantB, "Encarnación")
	now := date.Now(client.Context())
	benefitB := createBenefit(t, client, merchantB, category, "Beneficio de B", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

	client.ActingAs(&adminA).
		Put(fmt.Sprintf("/comercio/beneficios/%d", benefitB.ID), merchantBenefitForm(category.ID, branchB.ID)).
		AssertNotFound()

	fresh, err := model.Fresh(client.Context(), &benefitB)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.BenefitPublished {
		t.Fatalf("el beneficio ajeno cambió a %q", fresh.Status)
	}
}

func merchantBenefitForm(categoryID, branchID int64) url.Values {
	values := url.Values{
		"category_id":        {fmt.Sprint(categoryID)},
		"title":              {"Promoción del comercio"},
		"description":        {"Descripción de la promoción"},
		"type":               {models.BenefitPercentage},
		"regular_price":      {"80000"},
		"discount_value":     {"10"},
		"preferred_price":    {"72000"},
		"conditions":         {"Presentar el cupón antes de pagar."},
		"starts_at":          {"2026-12-01"},
		"ends_at":            {"2026-12-31"},
		"weekly_schedule":    {"lunes: 08:00-18:00"},
		"coupon_valid_hours": {"48"},
		"stock":              {"10"},
	}
	values["branch_ids[]"] = []string{fmt.Sprint(branchID)}

	return values
}
