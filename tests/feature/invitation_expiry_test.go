package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestExpiredInvitationShowsAHelpfulPage(t *testing.T) {
	client := tests.New(t)
	organization, program := createOrganizationBase(t, client)
	admin := client.Create(factories.User)

	invitation := models.Invitation{
		OrganizationID:   organization.ID,
		BenefitProgramID: program.ID,
		Email:            strings.ToLower(str.Random(6)) + "@example.com",
		Token:            str.Random(48),
		InvitedBy:        admin.ID,
		ExpiresAt:        time.Now().Add(-time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	client.Get("/register/" + invitation.Token).
		AssertInertia("Auth/InvitationExpired").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("reason", "expired").Etc()
		})
}

func TestAcceptedInvitationShowsAcceptedState(t *testing.T) {
	client := tests.New(t)
	organization, program := createOrganizationBase(t, client)
	admin := client.Create(factories.User)

	accepted := time.Now().Add(-time.Minute)
	expires := time.Now().Add(time.Hour)
	invitation := models.Invitation{
		OrganizationID:   organization.ID,
		BenefitProgramID: program.ID,
		Email:            strings.ToLower(str.Random(6)) + "@example.com",
		Token:            str.Random(48),
		InvitedBy:        admin.ID,
		ExpiresAt:        expires,
		AcceptedAt:       &accepted,
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	client.Get("/register/" + invitation.Token).
		AssertInertia("Auth/InvitationExpired").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("reason", "accepted").Etc()
		})
}

func TestOrganizationCanResendAnInvitation(t *testing.T) {
	client := tests.New(t)
	organization, program := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, organization)

	invitation := models.Invitation{
		OrganizationID:   organization.ID,
		BenefitProgramID: program.ID,
		Email:            strings.ToLower(str.Random(6)) + "@example.com",
		Token:            str.Random(48),
		InvitedBy:        admin.ID,
		ExpiresAt:        time.Now().Add(-time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).From("/organization/invitations").
		Post("/organization/invitations/"+itoa(invitation.ID)+"/resend", url.Values{}).
		AssertRedirect("/organization/invitations")

	count, err := model.Query[models.Invitation]().
		WhereEq("organization_id", organization.ID).
		WhereEq("email", invitation.Email).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count < 2 {
		t.Fatalf("se esperaba una invitación renovada, total = %d", count)
	}
}
