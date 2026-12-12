package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanViewAndUpdateTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	client.ActingAs(&user).Get("/app/profile").AssertOK()

	client.ActingAs(&user).From("/app/profile").Put("/app/profile", url.Values{
		"name":  {"Nombre Actualizado"},
		"email": {user.Email},
	}).AssertRedirect("/app/profile")

	fresh, err := model.Fresh(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Name != "Nombre Actualizado" {
		t.Fatalf("nombre = %q, se esperaba %q", fresh.Name, "Nombre Actualizado")
	}
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	client.ActingAs(&user).Put("/app/profile/password", url.Values{
		"current_password":      {"incorrecta"},
		"password":              {"nueva-clave-123"},
		"password_confirmation": {"nueva-clave-123"},
	}).AssertInvalid("current_password")

	client.ActingAs(&user).Put("/app/profile/password", url.Values{
		"current_password":      {"password"},
		"password":              {"nueva-clave-123"},
		"password_confirmation": {"nueva-clave-123"},
	}).AssertValid()

	client.NewBrowser().Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"nueva-clave-123"},
	}).AssertRedirect("/app")
}

func TestUsersCanCloseAnotherOfTheirSessions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	if err := db.Table("sessions").Insert(client.Context(), db.Values{
		"id":            "otra-sesion",
		"user_id":       user.ID,
		"payload":       "{}",
		"last_activity": date.Now(client.Context()),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).From("/app/profile").Post("/app/sessions/otra-sesion/logout", nil).
		AssertRedirect("/app/profile")

	count, err := db.Table("sessions").WhereEq("id", "otra-sesion").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("quedaron %d filas de la sesión cerrada", count)
	}
}

func TestUsersCannotCloseSomeoneElsesSession(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)
	other := client.Create(factories.User)

	if err := db.Table("sessions").Insert(client.Context(), db.Values{
		"id":            "sesion-ajena",
		"user_id":       other.ID,
		"payload":       "{}",
		"last_activity": date.Now(client.Context()),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post("/app/sessions/sesion-ajena/logout", nil).AssertNotFound()

	count, err := db.Table("sessions").WhereEq("id", "sesion-ajena").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("la sesión ajena quedó en %d filas, se esperaba 1", count)
	}
}
