package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/site"
	"app/tests"
)

func TestLegalRoutesRemainSingleSourceAndGated(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"privacy", "terms"},
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/privacidad").AssertNotFound()
	client.Get("/terminos").AssertNotFound()
	client.Get("/sitemap.xml").AssertOK().
		AssertDontSee("/privacidad").
		AssertDontSee("/terminos")
	client.Get("/llms.txt").AssertOK().
		AssertDontSee("/privacidad").
		AssertDontSee("/terminos")

	client.Get("/contacto").AssertOK().
		AssertSee("Motivo de contacto").
		AssertSee("hola@nonify.app").
		AssertSee("beneficios@nonify.app").
		AssertSee(`data-reason="comercial"`).
		AssertSee(`content="noindex, follow"`).
		AssertSee(`rel="canonical" href="https://nonify.app/contacto"`)

	client.Get("/contacto?motivo=beneficios").AssertOK().
		AssertSee(`data-reason="beneficios"`).
		AssertSee("Consultar sobre beneficios")
}

func TestTurnstileSiteKeyAndCSPAreOptionalAndScoped(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().
		AssertDontSee("challenges.cloudflare.com/turnstile").
		AssertHeaderContains("Content-Security-Policy-Report-Only", "https://challenges.cloudflare.com").
		AssertHeaderContains("Content-Security-Policy-Report-Only", "https://res.cloudinary.com").
		AssertHeaderContains("Content-Security-Policy-Report-Only", "frame-src https://challenges.cloudflare.com")

	t.Setenv("TURNSTILE_SITE_KEY", "site-key-publica")
	t.Setenv("TURNSTILE_SECRET_KEY", "secret-key-publica")
	client.Get("/").AssertOK().
		AssertSee(`data-sitekey="site-key-publica"`).
		AssertSee("https://challenges.cloudflare.com/turnstile/v0/api.js")
}

func TestCommercialLeadStatusFlowValidatesAndAudits(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	lead := models.CommercialLead{
		Kind:        models.LeadOrganization,
		TradeName:   "Empresa Estado",
		LegalName:   "Empresa Estado SA",
		TaxID:       "800-111111-1",
		ContactName: "Responsable",
		Email:       "estado@empresa.test",
		Phone:       "0981000000",
		Status:      models.LeadNew,
	}
	if err := model.Create(client.Context(), &lead); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		From("/admin/leads").
		Post(fmt.Sprintf("/admin/leads/%d/status", lead.ID), url.Values{"status": {"inventado"}}).
		AssertRedirectBackWithErrors("status")

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/leads/%d/status", lead.ID), url.Values{"status": {models.LeadQualified}, "note": {"Llamada realizada"}}).
		AssertRedirect("/admin/leads")

	fresh, err := model.Fresh(client.Context(), &lead)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.LeadQualified {
		t.Fatalf("estado = %q, se esperaba qualified", fresh.Status)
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

func TestCommercialLeadStatusRejectsTerminalRegression(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))
	lead := models.CommercialLead{
		Kind:        models.LeadOrganization,
		TradeName:   "Empresa Terminal",
		LegalName:   "Empresa Terminal SA",
		TaxID:       "800-222222-2",
		ContactName: "Responsable",
		Email:       "terminal@empresa.test",
		Phone:       "0981000000",
		Status:      models.LeadApproved,
	}
	if err := model.Create(client.Context(), &lead); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/leads/%d/status", lead.ID), url.Values{"status": {models.LeadContacted}}).
		AssertStatus(409)
}

func TestTurnstileRequiresBothKeysAndWidgetMatches(t *testing.T) {
	t.Setenv("TURNSTILE_SITE_KEY", "solo-site-key")
	t.Setenv("TURNSTILE_SECRET_KEY", "")
	client := tests.New(t)
	client.Get("/").AssertOK().AssertDontSee("challenges.cloudflare.com/turnstile/v0/api.js")
	client.Post("/demo-request", validLeadForm()).AssertRedirectContains("/#solicitud")

	t.Setenv("TURNSTILE_SITE_KEY", "site-key")
	t.Setenv("TURNSTILE_SECRET_KEY", "secret-key")
	client.Get("/").AssertOK().AssertSee("challenges.cloudflare.com/turnstile/v0/api.js")
}
