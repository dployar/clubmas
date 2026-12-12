package unit_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestDemoSeederCreatesUsableData(t *testing.T) {
	client := tests.New(t)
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
	if users < 5 {
		t.Fatalf("usuarios = %d, se esperaban al menos 5", users)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "admin@clubmas.test").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !admin.IsSuperadmin {
		t.Fatal("el usuario admin debe ser superadministrador")
	}

	benefits, err := model.Query[models.Benefit]().WhereEq("status", models.BenefitPublished).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if benefits < 3 {
		t.Fatalf("beneficios publicados = %d, se esperaban al menos 3", benefits)
	}

	memberships, err := model.Query[models.OrganizationMembership]().WhereEq("status", models.MembershipActive).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if memberships < 10 {
		t.Fatalf("membresías activas = %d, se esperaban al menos 10", memberships)
	}

	redemptions, err := model.Query[models.Redemption]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if redemptions < 1 {
		t.Fatal("debe existir al menos un canje")
	}

	subscriptions, err := model.Query[models.Subscription]().WhereEq("status", models.SubscriptionActive).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if subscriptions < 1 {
		t.Fatal("debe existir una suscripción activa")
	}

	records, err := model.Query[models.BillingRecord]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if records < 1 {
		t.Fatal("debe existir un registro de facturación")
	}

	payments, err := model.Query[models.Payment]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if payments < 1 {
		t.Fatal("debe existir un pago de demostración")
	}

	leads, err := model.Query[models.CommercialLead]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if leads < 1 {
		t.Fatal("debe existir una solicitud comercial")
	}
}
