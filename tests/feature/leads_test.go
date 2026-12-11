package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCommercialLeadCanBeSubmitted(t *testing.T) {
	client := tests.New(t)

	client.Post("/solicitud", validLeadForm()).AssertRedirectContains("/#solicitud")
	client.Post("/solicitar-demo", validLeadForm()).AssertRedirectContains("/#solicitud")

	count, err := model.Query[models.CommercialLead]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("solicitudes = %d, se esperaban 2", count)
	}

	lead, err := model.Query[models.CommercialLead]().WhereEq("email", "contacto@empresa.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if lead.Status != models.LeadNew {
		t.Fatalf("estado = %q, se esperaba new", lead.Status)
	}
	if lead.TradeName != "Empresa Demo" || lead.Kind != models.LeadOrganization {
		t.Fatalf("solicitud inesperada: %+v", lead)
	}
}

func TestCommercialLeadRejectsInvalidData(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/solicitud", url.Values{
		"kind":       {"organization"},
		"trade_name": {""},
		"email":      {"no-es-un-correo"},
	}).AssertRedirectBackWithErrors("trade_name", "email")

	count, err := model.Query[models.CommercialLead]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("solicitudes = %d, se esperaba 0", count)
	}
}

func TestSuperadminApprovesLeadAndInvitesResponsible(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	roleNamed(t, client, "org_admin")

	lead := models.CommercialLead{
		Kind:        models.LeadOrganization,
		TradeName:   "Nueva Empresa",
		LegalName:   "Nueva Empresa SA",
		TaxID:       "800-123456-7",
		ContactName: "Responsable",
		Email:       "responsable@empresa.test",
		Phone:       "0981000000",
		Status:      models.LeadNew,
	}
	if err := model.Create(client.Context(), &lead); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/solicitudes/%d/aprobar", lead.ID), nil).
		AssertRedirect("/admin/solicitudes")

	approved, err := model.Fresh(client.Context(), &lead)
	if err != nil {
		t.Fatal(err)
	}
	if approved.Status != models.LeadApproved || approved.OrganizationID == nil {
		t.Fatalf("solicitud no aprobada: %+v", approved)
	}

	invitation, err := model.Query[models.Invitation]().WhereEq("email", "responsable@empresa.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if invitation.Role == nil || *invitation.Role != "org_admin" {
		t.Fatal("la invitación debe otorgar el rol de administrador empresarial")
	}

	client.Post("/registro", url.Values{
		"token":                 {invitation.Token},
		"name":                  {"Responsable Nuevo"},
		"email":                 {"responsable@empresa.test"},
		"password":              {"secreto123"},
		"password_confirmation": {"secreto123"},
	}).AssertRedirect("/verificar-correo")

	user, err := model.Query[models.User]().WhereEq("email", "responsable@empresa.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	hasRole, err := model.Query[models.UserRole]().
		WhereEq("user_id", user.ID).
		WhereEq("organization_id", *approved.OrganizationID).
		Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !hasRole {
		t.Fatal("el responsable debe quedar como administrador de la organización")
	}
}

func validLeadForm() url.Values {
	return url.Values{
		"kind":                      {models.LeadOrganization},
		"trade_name":                {"Empresa Demo"},
		"legal_name":                {"Empresa Demo SA"},
		"tax_id":                    {"800-000000-0"},
		"contact_name":              {"Contacto Demo"},
		"email":                     {"contacto@empresa.test"},
		"phone":                     {"0981000000"},
		"approximate_beneficiaries": {"25"},
		"program_kind":              {models.ProgramEmployees},
		"message":                   {"Queremos una demo."},
	}
}
