package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/app/profile").AssertRedirect("/login")
}

func TestUsersCanLogInWithValidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/").
		AssertAuthenticatedAs(&user)
}

func TestUsersCannotLogInWithInvalidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"incorrecta"},
	}).AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestSuperadminIsRedirectedToAdminAfterLogin(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	client.Post("/login", url.Values{
		"email":    {admin.Email},
		"password": {"password"},
	}).AssertRedirect("/admin")
}

func TestOrganizationAdminIsRedirectedToOrganizationAfterLogin(t *testing.T) {
	client := tests.New(t)
	organization, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, organization)

	client.Post("/login", url.Values{
		"email":    {admin.Email},
		"password": {"password"},
	}).AssertRedirect("/organization")
}

func TestMerchantUserIsRedirectedToMerchantAfterLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	merchant := models.Merchant{Name: "Comercio Demo", Slug: "comercio-dashboard", Status: models.MerchantActive}
	if err := model.Create(client.Context(), &merchant); err != nil {
		t.Fatal(err)
	}
	role := models.Role{Name: "merchant_admin", Label: "Administrador de comercio"}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}
	merchantID := merchant.ID
	if err := model.Create(client.Context(), &models.UserRole{
		UserID:     user.ID,
		RoleID:     role.ID,
		MerchantID: &merchantID,
	}); err != nil {
		t.Fatal(err)
	}

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/merchant")
}

func TestBeneficiaryIsRedirectedToAppAfterLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/app")
}

func TestAuthenticatedUsersLeaveLoginForTheirDashboard(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	client.ActingAs(&admin).Get("/login").AssertRedirect("/admin")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).
		AssertRedirect("/login").
		AssertGuest()
}

func TestBrandLinkOpensThePublicLanding(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK()
}
