package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services/legalacceptance"
	"app/services/representation"
	"app/tests"
)

func createLegalFixtureVersion(t *testing.T, client *laraveltest.Client, docID, version, text, classification string, approved bool) models.LegalDocumentVersion {
	t.Helper()
	versionRow := models.LegalDocumentVersion{
		DocumentID:           docID,
		Slug:                 "fixture-" + docID,
		Version:              version,
		SHA256:               legalacceptance.SHA256Text(text),
		PresentedText:        text,
		Language:             "es",
		EffectiveFrom:        time.Now().UTC().Add(-time.Hour),
		ChangeClassification: classification,
		Approved:             approved,
	}
	if approved {
		by := "abogado-fixture"
		now := time.Now().UTC()
		versionRow.ApprovedBy = &by
		versionRow.ApprovedAt = &now
		versionRow.PublishedAt = &now
	}
	if err := model.Create(client.Context(), &versionRow); err != nil {
		t.Fatal(err)
	}
	return versionRow
}

func recordSubscriptionContractFixture(t *testing.T, client *laraveltest.Client, org models.Organization, platform models.User) models.User {
	t.Helper()
	representative := createOrganizationAdmin(t, client, org)
	version := createLegalFixtureVersion(t, client, "fixture-subscription-contract", "1", "Contrato SaaS ficticio", models.ChangeMaterial, true)
	if err := model.Update(client.Context(), &version, db.Values{"slug": "contrato-suscripcion"}); err != nil {
		t.Fatal(err)
	}
	_, err := representation.Grant(client.Context(), representation.GrantInput{
		UserID: representative.ID, OrganizationID: &org.ID, Scope: models.EventSubscriptionContract,
	}, &platform, "")
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&representative).PostJSON("/legal/acceptances",
		acceptPayload(version, models.EventSubscriptionContract, "subscription-fixture")).AssertStatus(http.StatusCreated)
	return representative
}

func TestSubscriptionActivationRejectsRevokedRepresentativeWithoutErasingEvidence(t *testing.T) {
	client := tests.New(t)
	platform := client.Create(factories.User.State(factories.Superadmin))
	org, _ := createOrganizationBase(t, client)
	sub := models.Subscription{OrganizationID: org.ID, Status: models.SubscriptionTrialing, CutoffDay: 1}
	if err := model.Create(client.Context(), &sub); err != nil {
		t.Fatal(err)
	}
	activate := fmt.Sprintf("/admin/subscriptions/%d/accept", org.ID)
	client.ActingAs(&platform).Post(activate, nil).AssertStatus(http.StatusConflict)
	representative := recordSubscriptionContractFixture(t, client, org, platform)
	grant, err := model.Query[models.ContractualRepresentation]().WhereEq("organization_id", org.ID).
		WhereEq("user_id", representative.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := representation.Revoke(client.Context(), grant.ID, &platform, "fixture", time.Now(), ""); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&platform).Post(activate, nil).AssertStatus(http.StatusConflict)
	count, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("organization_id", org.ID).
		WhereEq("event_type", models.EventSubscriptionContract).Count(client.Context())
	if err != nil || count != 1 {
		t.Fatalf("la revocación alteró la evidencia: %d %v", count, err)
	}
}

func acceptPayload(version models.LegalDocumentVersion, eventType, key string) map[string]any {
	payload := map[string]any{
		"document_id":           version.DocumentID,
		"version":               version.Version,
		"event_type":            eventType,
		"presented_text_sha256": version.SHA256,
		"acceptance_method":     models.MethodExplicitCheckbox,
	}
	if key != "" {
		payload["idempotency_key"] = key
	}
	return payload
}

func grantLegalRepresentation(t *testing.T, client *laraveltest.Client, userID, orgID int64) {
	t.Helper()
	grantedBy := userID
	grantedAt := time.Now().UTC().Add(-time.Hour)
	org := orgID
	row := models.ContractualRepresentation{
		UserID:         userID,
		OrganizationID: &org,
		Scope:          "contractual",
		GrantedBy:      grantedBy,
		GrantedAt:      grantedAt,
	}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
}

func jsonBody(t *testing.T, res *webtest.Response) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatalf("respuesta no JSON: %s", res.Body)
	}
	return body
}

func TestLegalAcceptanceContractualIdempotencyAndRepresentation(t *testing.T) {
	client := tests.New(t)
	org, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, org)
	grantLegalRepresentation(t, client, admin.ID, org.ID)
	outsider := client.Create(factories.User)
	version := createLegalFixtureVersion(t, client, "DOC-TEST-TERMS", "0.1-fixture", "Texto contractual ficticio", models.ChangeMaterial, true)
	unapproved := createLegalFixtureVersion(t, client, "DOC-TEST-UNAPPROVED", "0.1-fixture", "Borrador ficticio", models.ChangeMaterial, false)

	// Documento no aprobado no se expone ni acepta.
	client.ActingAs(&admin).Get("/legal/documents/DOC-TEST-UNAPPROVED/current").AssertStatus(http.StatusNotFound)
	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(unapproved, models.EventContractualTerms, "key-unapproved")).
		AssertStatus(http.StatusNotFound)

	// Usuario sin capacidad de representación: 403.
	client.ActingAs(&outsider).PostJSON("/legal/acceptances", acceptPayload(version, models.EventContractualTerms, "key-outsider")).
		AssertStatus(http.StatusForbidden)

	// Hash manipulado: 422.
	bad := acceptPayload(version, models.EventContractualTerms, "key-bad")
	bad["presented_text_sha256"] = "0000000000000000000000000000000000000000000000000000000000000000"
	client.ActingAs(&admin).PostJSON("/legal/acceptances", bad).AssertStatus(http.StatusUnprocessableEntity)

	// Aceptación válida e idempotencia por clave de solicitud.
	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(version, models.EventContractualTerms, "key-1")).
		AssertStatus(http.StatusCreated)
	again := client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(version, models.EventContractualTerms, "key-1")).
		AssertStatus(http.StatusOK)
	first := jsonBody(t, again)
	events, err := model.Query[models.LegalAcceptanceEvent]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].IntegrityHash != first["integrity_hash"] {
		t.Fatalf("idempotencia falló: eventos=%d", len(events))
	}
	if events[0].RepresentationCapacity == nil || *events[0].RepresentationCapacity != models.CapacityAuthorizedRepresentative {
		t.Fatal("debe registrarse capacidad de representación verificada")
	}

	// La versión exacta se recupera con su snapshot y hash verificable.
	current := client.ActingAs(&admin).Get("/legal/documents/DOC-TEST-TERMS/current").AssertStatus(http.StatusOK)
	doc := jsonBody(t, current)
	if doc["presented_text"] != "Texto contractual ficticio" || doc["sha256"] != version.SHA256 {
		t.Fatal("el snapshot exacto recuperado no coincide")
	}
}

func TestLegalConsentCyclesWithdrawalAndRegrant(t *testing.T) {
	client := tests.New(t)
	org, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, org)
	version := createLegalFixtureVersion(t, client, "DOC-TEST-PRIVACY", "0.1-fixture", "Aviso de privacidad ficticio", models.ChangeMaterial, true)

	// Sin base jurídica que lo exija: no se pide consentimiento de privacidad.
	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(version, models.EventPrivacyNotice, "key-notice")).
		AssertStatus(http.StatusCreated)

	// Marketing: otorgar → retirar → volver a otorgar (múltiples ciclos legítimos).
	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(version, models.EventMarketingConsent, "key-mark-1")).
		AssertStatus(http.StatusCreated)
	granted, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("event_type", models.EventMarketingConsent).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).PostJSON(fmt.Sprintf("/legal/consents/%d/withdraw", granted.ID), map[string]any{"idempotency_key": "key-withdraw-1"}).
		AssertStatus(http.StatusCreated)
	client.ActingAs(&admin).PostJSON(fmt.Sprintf("/legal/consents/%d/withdraw", granted.ID), map[string]any{"idempotency_key": "key-withdraw-1"}).
		AssertStatus(http.StatusOK)

	active, _, err := legalacceptance.EffectiveConsent(client.Context(), models.ConsentMarketing, admin.ID, org.ID, 0)
	if err != nil || active {
		t.Fatalf("el retiro debe dejar el consentimiento inactivo: active=%v err=%v", active, err)
	}

	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(version, models.EventMarketingConsent, "key-mark-2")).
		AssertStatus(http.StatusCreated)
	active, _, err = legalacceptance.EffectiveConsent(client.Context(), models.ConsentMarketing, admin.ID, org.ID, 0)
	if err != nil || !active {
		t.Fatalf("el nuevo otorgamiento debe reactivar el consentimiento: active=%v err=%v", active, err)
	}

	count, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("event_type", models.EventMarketingConsent).Count(client.Context())
	if err != nil || count != 2 {
		t.Fatalf("deben conservarse ambos ciclos: count=%d err=%v", count, err)
	}
}

func TestLegalVersioningMaterialVsEditorial(t *testing.T) {
	client := tests.New(t)
	org, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, org)
	grantLegalRepresentation(t, client, admin.ID, org.ID)
	first := createLegalFixtureVersion(t, client, "DOC-TEST-TERMS", "0.1-fixture", "Versión inicial ficticia", models.ChangeMaterial, true)
	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(first, models.EventContractualTerms, "key-v1")).
		AssertStatus(http.StatusCreated)

	// Corrección editorial: no exige reaceptación y la versión anterior deja de ser la vigente.
	_ = createLegalFixtureVersion(t, client, "DOC-TEST-TERMS", "0.2-fixture", "Versión inicial ficticia corregida", models.ChangeEditorial, true)
	current := jsonBody(t, client.ActingAs(&admin).Get("/legal/documents/DOC-TEST-TERMS/current").AssertStatus(http.StatusOK))
	if current["version"] != "0.2-fixture" {
		t.Fatal("debe resolver la versión vigente más reciente")
	}

	// Cambio material: exige reaceptación vinculada al evento previo.
	material := createLegalFixtureVersion(t, client, "DOC-TEST-TERMS", "0.3-fixture", "Cambio material ficticio", models.ChangeMaterial, true)
	res := client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(material, models.EventContractualReacceptance, "key-v3"))
	res.AssertStatus(http.StatusCreated)
	reacceptance := jsonBody(t, res)
	stored, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("idempotency_key", "key-v3").First(client.Context())
	if err != nil || stored.SupersedesID == nil || reacceptance["supersedes_id"] == nil {
		t.Fatalf("la reaceptación debe vincularse al evento anterior: %v", err)
	}
}

func TestLegalExportAppliesFiltersAndHashesTokenAtRest(t *testing.T) {
	client := tests.New(t)
	org, _ := createOrganizationBase(t, client)
	adminUser := createOrganizationAdmin(t, client, org)
	grantLegalRepresentation(t, client, adminUser.ID, org.ID)
	superadmin := client.Create(factories.User.State(factories.Superadmin))
	version := createLegalFixtureVersion(t, client, "DOC-TEST-TERMS", "0.1-fixture", "Texto para exportación filtrada", models.ChangeMaterial, true)
	client.ActingAs(&adminUser).PostJSON("/legal/acceptances", acceptPayload(version, models.EventContractualTerms, "filter-terms")).
		AssertStatus(http.StatusCreated)
	client.ActingAs(&adminUser).PostJSON("/legal/acceptances", acceptPayload(version, models.EventPrivacyNotice, "filter-notice")).
		AssertStatus(http.StatusCreated)

	res := client.ActingAs(&superadmin).PostJSON("/legal/acceptances/export", map[string]any{
		"organization_id": org.ID,
		"event_type":      models.EventContractualTerms,
	}).AssertStatus(http.StatusCreated)
	export := jsonBody(t, res)
	if export["row_count"] != float64(1) {
		t.Fatalf("la exportación filtrada debe tener 1 fila: %v", export["row_count"])
	}
	token, _ := export["download_token"].(string)
	if len(token) != 48 {
		t.Fatalf("token inesperado: %q", token)
	}
	stored, err := model.Query[models.EvidenceExport]().Find(client.Context(), int64(export["id"].(float64)))
	if err != nil {
		t.Fatal(err)
	}
	if stored.DownloadToken == token || len(stored.DownloadToken) != 64 {
		t.Fatal("en base solo debe persistirse el hash SHA-256 del token")
	}

	url := fmt.Sprintf("/legal/acceptances/exports/%d/download?token=%s", stored.ID, token)
	download := client.ActingAs(&superadmin).Get(url).AssertOK()
	if !strings.Contains(download.Body, `"event_type":"contractual_terms"`) || strings.Contains(download.Body, `"event_type":"privacy_notice_acknowledgement"`) {
		t.Fatalf("la descarga debe respetar el filtro: %s", download.Body)
	}
	client.ActingAs(&superadmin).Get(url).AssertStatus(http.StatusForbidden)
}

func TestLegalExportUsesPostAndSingleUseDownload(t *testing.T) {
	client := tests.New(t)
	org, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, org)
	grantLegalRepresentation(t, client, admin.ID, org.ID)
	superadmin := client.Create(factories.User.State(factories.Superadmin))
	version := createLegalFixtureVersion(t, client, "DOC-TEST-TERMS", "0.1-fixture", "Texto para exportación", models.ChangeMaterial, true)
	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(version, models.EventContractualTerms, "key-export")).
		AssertStatus(http.StatusCreated)

	// Usuario normal no puede exportar.
	client.ActingAs(&admin).PostJSON("/legal/acceptances/export", map[string]any{"organization_id": org.ID}).
		AssertStatus(http.StatusForbidden)
	// GET no genera exportación.
	client.ActingAs(&superadmin).Get("/legal/acceptances/export").AssertStatus(http.StatusMethodNotAllowed)

	res := client.ActingAs(&superadmin).PostJSON("/legal/acceptances/export", map[string]any{"organization_id": org.ID}).
		AssertStatus(http.StatusCreated)
	export := jsonBody(t, res)
	token, ok := export["download_token"].(string)
	if !ok || token == "" {
		t.Fatal("debe entregar token de descarga")
	}
	url := fmt.Sprintf("/legal/acceptances/exports/%.0f/download?token=%s", export["id"], token)
	client.ActingAs(&superadmin).Get(url).AssertOK().AssertSee(`"event_type":"contractual_terms"`)
	// Token de un solo uso.
	client.ActingAs(&superadmin).Get(url).AssertStatus(http.StatusForbidden)
}
