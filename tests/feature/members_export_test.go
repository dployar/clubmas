package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMembersExportIsScopedAuditedAndSafeForSpreadsheets(t *testing.T) {
	client := tests.New(t)
	organization, program := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, organization)
	otherOrganization, otherProgram := createOrganizationBase(t, client)
	user := client.Create(factories.User)
	if err := model.Update(client.Context(), &user, map[string]any{"name": "\t =1+1"}); err != nil {
		t.Fatal(err)
	}

	for _, member := range []models.OrganizationMembership{
		{OrganizationID: organization.ID, BenefitProgramID: program.ID, UserID: &user.ID, Email: user.Email, Status: models.MembershipActive},
		{OrganizationID: otherOrganization.ID, BenefitProgramID: otherProgram.ID, Email: "private@example.test", Status: models.MembershipActive},
	} {
		if err := model.Create(client.Context(), &member); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("/organization/members/export").AssertRedirect("/login")
	client.ActingAs(&admin).Get("/organization/members/export").
		AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertSee(user.Email).
		AssertSee("' =1+1").
		AssertDontSee("private@example.test")

	audit, err := model.Query[models.AuditLog]().
		WhereEq("action", "organization.members.exported").
		WhereEq("auditable_id", organization.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if audit.UserID == nil || *audit.UserID != admin.ID {
		t.Fatalf("unexpected export actor: %v", audit.UserID)
	}
}
