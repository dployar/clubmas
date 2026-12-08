package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSuperadminCanCreateAMerchantWithABranchAndOperator(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	operator := client.Create(factories.User)

	role := models.Role{Name: "merchant_operator", Label: "Operador"}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/admin/comercios", url.Values{
		"name":        {"Lavadero Demo"},
		"slug":        {"lavadero-demo"},
		"description": {"Lavadero de demostración"},
		"status":      {"active"},
	}).AssertRedirectContains("/admin/comercios/")

	merchant, err := model.Query[models.Merchant]().WhereEq("slug", "lavadero-demo").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/comercios/%d/sucursales", merchant.ID), url.Values{
		"name":            {"Central"},
		"address":         {"Av. Siempre 100"},
		"city":            {"Asunción"},
		"weekly_schedule": {`{"lunes":"08:00-18:00"}`},
	}).AssertRedirect(fmt.Sprintf("/admin/comercios/%d", merchant.ID))

	count, err := model.Query[models.MerchantBranch]().WhereEq("merchant_id", merchant.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("sucursales = %d, se esperaba 1", count)
	}

	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/comercios/%d/usuarios", merchant.ID), url.Values{
		"email": {operator.Email},
		"role":  {"merchant_operator"},
	}).AssertRedirect(fmt.Sprintf("/admin/comercios/%d", merchant.ID))

	assigned, err := model.Query[models.UserRole]().
		WhereEq("user_id", operator.ID).
		WhereEq("merchant_id", merchant.ID).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if assigned != 1 {
		t.Fatalf("asignaciones = %d, se esperaba 1", assigned)
	}
}

func TestNonSuperadminCannotManageMerchants(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/admin/comercios").AssertForbidden()
}
