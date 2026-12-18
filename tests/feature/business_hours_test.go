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

func TestMerchantBranchScheduleValidation(t *testing.T) {
	client := tests.New(t)
	merchant := createMerchant(t, client, "Comercio horarios", models.MerchantActive)
	admin := createMerchantOperator(t, client, merchant, "merchant_admin")
	branch := createBranch(t, client, merchant, "Asunción")

	base := func(schedule string) url.Values {
		return url.Values{
			"name":            {branch.Name},
			"address":         {branch.Address},
			"city":            {branch.City},
			"weekly_schedule": {schedule},
		}
	}

	invalid := []string{
		`{"lunes":"25:00-18:00"}`,
		`{"lunes":"08:00-08:00"}`,
		`{"lunes":"08:00-18:00","feriado":"09:00-12:00"}`,
		`{"lunes":"08:00-18:00"} adicional`,
	}
	path := fmt.Sprintf("/merchant/branches/%d", branch.ID)
	for _, schedule := range invalid {
		client.ActingAs(&admin).From("/merchant/branches").
			Put(path, base(schedule)).
			AssertInvalid("weekly_schedule")
	}

	client.ActingAs(&admin).From("/merchant/branches").
		Put(path, base(`{"lunes":"22:00-02:00","domingo":"09:00-13:00"}`)).
		AssertRedirect("/merchant/profile")

	fresh, err := model.Fresh(client.Context(), &branch)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.WeeklySchedule["lunes"] != "22:00-02:00" || fresh.WeeklySchedule["domingo"] != "09:00-13:00" {
		t.Fatalf("weekly_schedule = %#v", fresh.WeeklySchedule)
	}
	if _, exists := fresh.WeeklySchedule["martes"]; exists {
		t.Fatalf("martes no debía guardarse: %#v", fresh.WeeklySchedule)
	}
}

func TestAdminBranchRejectsInvalidSchedule(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	merchant := createMerchant(t, client, "Comercio admin horarios", models.MerchantActive)

	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/merchants/%d/branches", merchant.ID), url.Values{
		"name":            {"Central"},
		"address":         {"Av. Siempre 100"},
		"city":            {"Asunción"},
		"weekly_schedule": {`{"lunes":"08:00-08:00"}`},
	}).AssertInvalid("weekly_schedule")

	count, err := model.Query[models.MerchantBranch]().WhereEq("merchant_id", merchant.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("sucursales = %d, se esperaba 0", count)
	}
}

func TestMerchantBenefitRejectsInvalidScheduleJSON(t *testing.T) {
	client := tests.New(t)
	merchant := createMerchant(t, client, "Comercio beneficios horario", models.MerchantActive)
	admin := createMerchantOperator(t, client, merchant, "merchant_admin")
	category := createCategory(t, client, "Horarios")
	branch := createBranch(t, client, merchant, "Asunción")

	form := merchantBenefitForm(category.ID, branch.ID)
	form.Set("weekly_schedule", `{"lunes":"08:00-08:00"}`)
	client.ActingAs(&admin).From("/merchant/benefits/create").
		Post("/merchant/benefits", form).
		AssertInvalid("weekly_schedule")

	form.Set("weekly_schedule", `["lunes"]`)
	client.ActingAs(&admin).From("/merchant/benefits/create").
		Post("/merchant/benefits", form).
		AssertInvalid("weekly_schedule")

	form.Set("weekly_schedule", "lunes: 25:00-18:00")
	client.ActingAs(&admin).From("/merchant/benefits/create").
		Post("/merchant/benefits", form).
		AssertInvalid("weekly_schedule")

	form.Set("weekly_schedule", `{"lunes":"08:00-18:00","sabado":"09:00-13:00"}`)
	client.ActingAs(&admin).Post("/merchant/benefits", form).
		AssertRedirect("/merchant/benefits")

	benefit, err := model.Query[models.Benefit]().
		WhereEq("merchant_id", merchant.ID).
		WhereEq("title", "Promoción del comercio").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if benefit.WeeklySchedule == nil || (*benefit.WeeklySchedule)["lunes"] != "08:00-18:00" || (*benefit.WeeklySchedule)["sabado"] != "09:00-13:00" {
		t.Fatalf("weekly_schedule = %#v", benefit.WeeklySchedule)
	}
}
