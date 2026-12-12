package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanSaveTheirWhatsApp(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	client.ActingAs(&user).From("/app/profile").Put("/app/profile", url.Values{
		"name":  {user.Name},
		"email": {user.Email},
		"phone": {"+595 981 123 456"},
	}).AssertRedirect("/app/profile")

	fresh, err := model.Fresh(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Phone == nil || *fresh.Phone != "+595 981 123 456" {
		t.Fatalf("phone = %v, se esperaba el WhatsApp guardado", fresh.Phone)
	}

	client.ActingAs(&user).From("/app/profile").Put("/app/profile", url.Values{
		"name":  {user.Name},
		"email": {user.Email},
		"phone": {""},
	}).AssertRedirect("/app/profile")

	fresh, err = model.Fresh(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Phone != nil {
		t.Fatalf("el WhatsApp debería quedar vacío, se obtuvo %q", *fresh.Phone)
	}
}

func TestWhatsAppIsValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	long := ""
	for i := 0; i < 40; i++ {
		long += "9"
	}

	client.ActingAs(&user).Put("/app/profile", url.Values{
		"name":  {user.Name},
		"email": {user.Email},
		"phone": {long},
	}).AssertInvalid("phone")

	fresh, err := model.Fresh(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Phone != nil {
		t.Fatal("un WhatsApp inválido no debe guardarse")
	}

	_ = models.User{}
}
