package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCommercialLeadCanBeSubmitted(t *testing.T) {
	client := tests.New(t)

	client.Post("/demo-request", validLeadForm()).AssertRedirectContains("/#solicitud")
	// La segunda solicitud con el mismo correo dentro de la ventana antiduplicados
	// no debe crear otro prospecto ni otro correo.
	client.Post("/request-demo", validLeadForm()).AssertRedirectContains("/#solicitud")

	count, err := model.Query[models.CommercialLead]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("solicitudes = %d, se esperaba 1", count)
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
	if lead.Position == nil || *lead.Position != "Gerente de Personas" {
		t.Fatalf("cargo no guardado: %+v", lead.Position)
	}
	if lead.Source == nil || *lead.Source != "landing" {
		t.Fatalf("origen no guardado: %+v", lead.Source)
	}
	if lead.MarketingConsent {
		t.Fatal("el consentimiento de marketing debe ser falso por defecto")
	}
}

func TestCommercialLeadStoresOptionalMarketingConsent(t *testing.T) {
	client := tests.New(t)

	form := validLeadForm()
	form.Set("marketing_consent", "1")
	client.Post("/demo-request", form).AssertRedirectContains("/#solicitud")

	lead, err := model.Query[models.CommercialLead]().WhereEq("email", "contacto@empresa.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !lead.MarketingConsent {
		t.Fatal("el consentimiento de marketing debe guardarse cuando se marca")
	}
}

func TestCommercialLeadHoneypotIsIgnored(t *testing.T) {
	client := tests.New(t)

	form := validLeadForm()
	form.Set("company_website", "https://spam.example")
	client.Post("/demo-request", form).AssertRedirectContains("/#solicitud")

	count, err := model.Query[models.CommercialLead]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("solicitudes = %d, se esperaba 0", count)
	}
}

func TestCommercialLeadRequiresTurnstileWhenConfigured(t *testing.T) {
	t.Setenv("TURNSTILE_SITE_KEY", "test-site-key")
	t.Setenv("TURNSTILE_SECRET_KEY", "test-secret")
	client := tests.New(t)

	client.From("/").
		Post("/demo-request", validLeadForm()).
		AssertRedirectBackWithErrors("cf-turnstile-response")

	count, err := model.Query[models.CommercialLead]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("solicitudes = %d, se esperaba 0", count)
	}
}

func TestCommercialLeadSurvivesMailFailure(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"MAIL_MAILER":    "resend",
		"RESEND_API_KEY": "",
	}))

	client.Post("/demo-request", validLeadForm()).AssertRedirectContains("/#solicitud")

	count, err := model.Query[models.CommercialLead]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("solicitudes = %d, se esperaba 1 aunque falle el correo", count)
	}
}

func TestSuperadminUpdatesLeadStatusWithAudit(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	lead := models.CommercialLead{
		Kind:        models.LeadOrganization,
		TradeName:   "Empresa Seguimiento",
		LegalName:   "Empresa Seguimiento SA",
		TaxID:       "800-765432-1",
		ContactName: "Responsable",
		Email:       "seguimiento@empresa.test",
		Phone:       "0981000000",
		Status:      models.LeadNew,
	}
	if err := model.Create(client.Context(), &lead); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/leads/%d/status", lead.ID), url.Values{"status": {models.LeadContacted}}).
		AssertRedirect("/admin/leads")

	updated, err := model.Fresh(client.Context(), &lead)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.LeadContacted {
		t.Fatalf("estado = %q, se esperaba contacted", updated.Status)
	}

	audit, err := model.Query[models.AuditLog]().
		WhereEq("action", "commercial_lead.status_changed").
		WhereEq("auditable_id", lead.ID).
		Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !audit {
		t.Fatal("el cambio de estado debe quedar auditado")
	}
}

func TestCommercialLeadRejectsInvalidData(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/demo-request", url.Values{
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
		Post(fmt.Sprintf("/admin/leads/%d/approve", lead.ID), nil).
		AssertRedirect("/admin/leads")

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

	client.Post("/register", url.Values{
		"token":                 {invitation.Token},
		"name":                  {"Responsable Nuevo"},
		"email":                 {"responsable@empresa.test"},
		"password":              {"secreto123"},
		"password_confirmation": {"secreto123"},
	}).AssertRedirect("/verify-email")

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
		"position":                  {"Gerente de Personas"},
		"email":                     {"contacto@empresa.test"},
		"phone":                     {"0981000000"},
		"source":                    {"landing"},
		"approximate_beneficiaries": {"25"},
		"program_kind":              {models.ProgramEmployees},
		"message":                   {"Queremos una demo."},
	}
}
