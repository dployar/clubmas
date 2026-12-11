package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestInvitationAndApprovalActivateMembership(t *testing.T) {
	client := tests.New(t)
	organization, program := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, organization)
	adminClient := client.ActingAs(&admin)

	email := "nuevo@example.com"
	adminClient.Post("/organization/invitations", url.Values{
		"email":              {email},
		"benefit_program_id": {fmt.Sprint(program.ID)},
	}).AssertRedirect("/organization/invitations")

	invitation, err := model.Query[models.Invitation]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if invitation.OrganizationID != organization.ID || invitation.BenefitProgramID != program.ID {
		t.Fatal("la invitación debe quedar asociada a la institución y su programa")
	}

	client.Post("/enroll/"+organization.EnrollmentToken, url.Values{
		"name":  {"Nuevo Beneficiario"},
		"email": {email},
	}).AssertOK()

	request, err := model.Query[models.EnrollmentRequest]().
		WhereEq("organization_id", organization.ID).
		WhereEq("email", email).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if request.Status != models.EnrollmentPending {
		t.Fatalf("estado de la solicitud = %q, se esperaba pending", request.Status)
	}

	adminClient.Post(fmt.Sprintf("/organization/enrollment-requests/%d/approve", request.ID), nil).
		AssertRedirect("/organization/enrollment-requests")

	membership, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organization.ID).
		WhereEq("email", email).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !membership.IsActive() {
		t.Fatalf("estado de la membresía = %q, se esperaba active", membership.Status)
	}
	if membership.ActivatedAt == nil {
		t.Fatal("la membresía aprobada debe registrar la fecha de alta")
	}
}

func TestSecondInstitutionAddsMembershipWithoutDuplicatingUser(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	organization, program := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, organization)

	client.ActingAs(&admin).Post("/organization/invitations", url.Values{
		"email":              {existing.Email},
		"benefit_program_id": {fmt.Sprint(program.ID)},
	}).AssertRedirect("/organization/invitations")

	users, err := model.Query[models.User]().WhereEq("email", existing.Email).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if users != 1 {
		t.Fatalf("usuarios con el correo = %d, se esperaba 1", users)
	}

	membership, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organization.ID).
		WhereEq("email", existing.Email).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if membership.UserID == nil || *membership.UserID != existing.ID {
		t.Fatal("la membresía debe vincularse a la cuenta existente")
	}
}

func createOrganizationBase(t *testing.T, client *laraveltest.Client) (models.Organization, models.BenefitProgram) {
	t.Helper()

	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa " + str.Random(6),
		LegalName:       "Empresa Demo SA",
		TaxID:           "800-" + str.Random(6),
		ContactName:     "Administrador",
		Email:           str.Random(10) + "@example.com",
		Phone:           "0981000000",
		Status:          models.OrganizationActive,
		EnrollmentToken: str.Random(32),
	}
	if err := model.Create(client.Context(), &organization); err != nil {
		t.Fatal(err)
	}

	program := models.BenefitProgram{
		OrganizationID: organization.ID,
		Kind:           models.ProgramEmployees,
		Name:           "Empleados",
	}
	if err := model.Create(client.Context(), &program); err != nil {
		t.Fatal(err)
	}

	return organization, program
}

func createOrganizationAdmin(t *testing.T, client *laraveltest.Client, organization models.Organization) models.User {
	t.Helper()

	user := client.Create(factories.User)

	role, err := model.Query[models.Role]().WhereEq("name", "org_admin").First(client.Context())
	if db.IsNotFound(err) {
		role = models.Role{Name: "org_admin", Label: "Administrador empresarial"}
		if err := model.Create(client.Context(), &role); err != nil {
			t.Fatal(err)
		}
	} else if err != nil {
		t.Fatal(err)
	}

	organizationID := organization.ID
	if err := model.Create(client.Context(), &models.UserRole{
		UserID:         user.ID,
		RoleID:         role.ID,
		OrganizationID: &organizationID,
	}); err != nil {
		t.Fatal(err)
	}

	return user
}

func giveActiveMembership(t *testing.T, client *laraveltest.Client, user models.User) models.OrganizationMembership {
	t.Helper()

	organization, program := createOrganizationBase(t, client)
	membership := models.OrganizationMembership{
		BenefitProgramID: program.ID,
		OrganizationID:   organization.ID,
		UserID:           &user.ID,
		Email:            user.Email,
		Status:           models.MembershipActive,
	}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	subscription := models.Subscription{OrganizationID: organization.ID, Status: models.SubscriptionActive, CutoffDay: 1}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}

	return membership
}
