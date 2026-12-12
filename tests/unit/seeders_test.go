package unit_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestDemoSeederCreatesNoAccountsInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))
	ctx := client.Context()

	if err := seeders.Roles(ctx); err != nil {
		t.Fatal(err)
	}
	if err := seeders.Demo(ctx); err != nil {
		t.Fatal(err)
	}

	users, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if users != 0 {
		t.Fatalf("usuarios creados en producción = %d, se esperaban 0", users)
	}

	verified, err := model.Query[models.User]().
		Where("email_verified_at", "!=", nil).
		Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if verified != 0 {
		t.Fatalf("cuentas verificadas en producción = %d, se esperaban 0", verified)
	}
}
