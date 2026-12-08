package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestOrganizationAdminCannotManageAnotherInstitution(t *testing.T) {
	client := tests.New(t)

	organizationA, _ := createOrganizationBase(t, client)
	adminA := createOrganizationAdmin(t, client, organizationA)

	organizationB, programB := createOrganizationBase(t, client)
	membershipB := models.OrganizationMembership{
		BenefitProgramID: programB.ID,
		OrganizationID:   organizationB.ID,
		Email:            "persona-b@example.com",
		Status:           models.MembershipActive,
	}
	if err := model.Create(client.Context(), &membershipB); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminA).
		Post(fmt.Sprintf("/empresa/beneficiarios/%d/suspender", membershipB.ID), nil).
		AssertNotFound()

	fresh, err := model.Fresh(client.Context(), &membershipB)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.MembershipActive {
		t.Fatalf("la membresía de otra institución no debe cambiar: estado = %q", fresh.Status)
	}
}
