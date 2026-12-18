package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func newMerchant(t *testing.T, client *laraveltest.Client) models.Merchant {
	t.Helper()

	merchant := models.Merchant{
		Name:        "Comercio " + str.Random(6),
		Slug:        "comercio-" + str.Random(8),
		Description: "Comercio de prueba",
		Status:      models.MerchantActive,
	}
	if err := model.Create(client.Context(), &merchant); err != nil {
		t.Fatal(err)
	}

	return merchant
}

func TestOrganizationAdminsCanChangeTheOrganizationAvatar(t *testing.T) {
	client := tests.New(t)
	organization, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, organization)

	client.ActingAs(&admin).From("/organization").Upload("/organization/avatar", nil, webtest.File{
		Field:   "avatar",
		Name:    "org.png",
		Content: avatarPNG(t),
	}).AssertRedirect("/organization")

	fresh, err := model.Query[models.Organization]().WhereEq("id", organization.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AvatarPublicID == nil {
		t.Fatal("se esperaba guardar la imagen de la organización")
	}

	client.ActingAs(&admin).From("/organization").Delete("/organization/avatar").AssertRedirect("/organization")

	fresh, err = model.Query[models.Organization]().WhereEq("id", organization.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AvatarPublicID != nil {
		t.Fatal("la imagen de la organización debería haberse eliminado")
	}
}

func TestMerchantAdminsCanChangeTheMerchantAvatar(t *testing.T) {
	client := tests.New(t)
	merchant := newMerchant(t, client)
	admin := createMerchantOperator(t, client, merchant, "merchant_admin")
	giveActiveMembership(t, client, admin)

	client.ActingAs(&admin).From("/merchant/profile").Upload("/merchant/avatar", nil, webtest.File{
		Field:   "avatar",
		Name:    "merchant.png",
		Content: avatarPNG(t),
	}).AssertRedirect("/merchant/profile")

	fresh, err := model.Query[models.Merchant]().WhereEq("id", merchant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AvatarPublicID == nil {
		t.Fatal("se esperaba guardar la imagen del comercio")
	}
}

func TestOrganizationAvatarIsNeverPublic(t *testing.T) {
	client := tests.New(t)
	organization, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, organization)

	publicID := "nonify/development/organizations/avatars/secreto"
	if err := model.Update(client.Context(), &organization, map[string]any{"avatar_public_id": publicID}); err != nil {
		t.Fatal(err)
	}
	avatarRoute := fmt.Sprintf("/media/avatars/organization/%d/md", organization.ID)

	// La página pública del comercio no debe incluir imágenes de organizaciones.
	merchant := newMerchant(t, client)
	res := client.Get(fmt.Sprintf("/merchants/%d", merchant.ID))
	res.AssertStatus(http.StatusOK)
	if strings.Contains(res.Body, publicID) || strings.Contains(res.Body, avatarRoute) {
		t.Fatal("el avatar de organización no debe exponerse en una página pública")
	}

	// Un usuario sin acceso no puede verla.
	other := client.Create(factories.User)
	giveActiveMembership(t, client, other)
	res = client.ActingAs(&other).Get("/organization")
	if res.Status == http.StatusOK && (strings.Contains(res.Body, publicID) || strings.Contains(res.Body, avatarRoute)) {
		t.Fatal("un usuario sin acceso no debe recibir la imagen de la organización")
	}

	// El administrador dueño ve la ruta autenticada, nunca el public_id.
	res = client.ActingAs(&admin).Get("/organization")
	if !strings.Contains(res.Body, avatarRoute) {
		t.Fatal("el administrador debería ver la ruta autenticada de su organización")
	}
	if strings.Contains(res.Body, publicID) {
		t.Fatal("el public_id no debe exponerse al frontend")
	}
}

func TestSuperadminCanChangeAnyEntityAvatar(t *testing.T) {
	client := tests.New(t)
	superadmin := client.Create(factories.User, func(user *models.User) {
		user.IsSuperadmin = true
	})

	merchant := newMerchant(t, client)

	client.ActingAs(&superadmin).From("/admin/merchants").Upload(fmt.Sprintf("/admin/merchants/%d/avatar", merchant.ID), nil, webtest.File{
		Field:   "avatar",
		Name:    "merchant.png",
		Content: avatarPNG(t),
	}).AssertRedirect("/admin/merchants")

	fresh, err := model.Query[models.Merchant]().WhereEq("id", merchant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AvatarPublicID == nil {
		t.Fatal("el superadministrador debería poder cambiar la imagen del comercio")
	}
}
