package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestBootstrapAdminRequiresVerificationAndCannotCreateASecondAdmin(t *testing.T) {
	client := tests.New(t)
	const email = "bootstrap@example.test"
	const password = "synthetic-bootstrap-password"

	client.Command("admin:bootstrap",
		laraveltest.Answer("Correo del primer administrador", email),
		laraveltest.Answer("Contraseña inicial", password),
	).AssertSuccessful().AssertOutputMissing(password)

	admin, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !admin.IsSuperadmin || admin.EmailVerifiedAt != nil || admin.Password == password {
		t.Fatal("bootstrap must create an unverified administrator with a hashed password")
	}

	client.ActingAs(&admin).Get("/admin").AssertRedirect("/verify-email")

	client.Command("admin:bootstrap",
		laraveltest.Answer("Correo del primer administrador", "second@example.test"),
		laraveltest.Answer("Contraseña inicial", password),
	).AssertFailed().AssertErrorOutputContains("ya existe un administrador")

	count, err := model.Query[models.User]().WhereEq("is_superadmin", true).Count(client.Context())
	if err != nil || count != 1 {
		t.Fatalf("expected exactly one administrator, got %d (%v)", count, err)
	}
}
