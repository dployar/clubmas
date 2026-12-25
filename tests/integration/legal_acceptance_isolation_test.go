package unit_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/services/legalacceptance"
	"app/tests"
)

func legalAcceptanceOrgAdmin(t *testing.T, client *laraveltest.Client, tradeName string) (models.Organization, models.User) {
	t.Helper()
	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       tradeName,
		LegalName:       tradeName + " SA",
		TaxID:           "800-000000-1",
		Email:           fmt.Sprintf("%s@example.test", tradeName),
		EnrollmentToken: str.Random(32),
		Status:          models.OrganizationActive,
	}
	if err := model.Create(client.Context(), &organization); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("name", "org_admin").First(client.Context())
	if db.IsNotFound(err) {
		role = models.Role{Name: "org_admin", Label: "Administrador empresarial"}
		if err := model.Create(client.Context(), &role); err != nil {
			t.Fatal(err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	orgID := organization.ID
	if err := model.Create(client.Context(), &models.UserRole{
		UserID:         user.ID,
		RoleID:         role.ID,
		OrganizationID: &orgID,
	}); err != nil {
		t.Fatal(err)
	}
	return organization, user
}

func legalAcceptanceVersion(t *testing.T, client *laraveltest.Client, docID, version, text string) models.LegalDocumentVersion {
	t.Helper()
	by := "fixture"
	now := time.Now().UTC()
	row := models.LegalDocumentVersion{
		DocumentID:           docID,
		Slug:                 "fixture-" + docID,
		Version:              version,
		SHA256:               legalacceptance.SHA256Text(text),
		PresentedText:        text,
		Language:             "es",
		EffectiveFrom:        now.Add(-time.Hour),
		ChangeClassification: models.ChangeMaterial,
		Approved:             true,
		ApprovedBy:           &by,
		ApprovedAt:           &now,
		PublishedAt:          &now,
	}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
	return row
}

func legalPayload(version models.LegalDocumentVersion, eventType, key string) map[string]any {
	return map[string]any{
		"document_id":           version.DocumentID,
		"version":               version.Version,
		"event_type":            eventType,
		"presented_text_sha256": version.SHA256,
		"acceptance_method":     models.MethodExplicitCheckbox,
		"idempotency_key":       key,
	}
}

func TestLegalAcceptanceIsolationBetweenOrganizations(t *testing.T) {
	client := tests.New(t)
	orgA, adminA := legalAcceptanceOrgAdmin(t, client, "organizacion-a")
	orgB, adminB := legalAcceptanceOrgAdmin(t, client, "organizacion-b")
	version := legalAcceptanceVersion(t, client, "DOC-TEST-TERMS", "0.1-fixture", "Texto contractual ficticio")

	client.ActingAs(&adminA).PostJSON("/legal/acceptances", legalPayload(version, models.EventContractualTerms, "a-1")).AssertStatus(http.StatusCreated)
	client.ActingAs(&adminB).PostJSON("/legal/acceptances", legalPayload(version, models.EventContractualTerms, "b-1")).AssertStatus(http.StatusCreated)

	// Historial aislado por tenant derivado del servidor.
	client.ActingAs(&adminA).Get("/legal/acceptances/history").AssertStatus(http.StatusOK)
	countA, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("organization_id", orgA.ID).Count(client.Context())
	if err != nil || countA != 1 {
		t.Fatalf("organización A debe tener 1 evento: count=%d err=%v", countA, err)
	}
	countB, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("organization_id", orgB.ID).Count(client.Context())
	if err != nil || countB != 1 {
		t.Fatalf("organización B debe tener 1 evento: count=%d err=%v", countB, err)
	}

	// Administrador de B no puede retirar un evento de A.
	eventA, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("organization_id", orgA.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&adminB).PostJSON(fmt.Sprintf("/legal/consents/%d/withdraw", eventA.ID), map[string]any{"idempotency_key": "b-cross"}).
		AssertStatus(http.StatusForbidden)

	// Exportación por superadmin de A no incluye eventos de B.
	superadmin := client.Create(factories.User.State(factories.Superadmin))
	type exportResponse struct {
		ID            int64  `json:"id"`
		DownloadToken string `json:"download_token"`
		SHA256        string `json:"sha256"`
		RowCount      int    `json:"row_count"`
	}
	export := client.ActingAs(&superadmin).
		PostJSON("/legal/acceptances/export", map[string]any{"organization_id": orgA.ID}).
		AssertStatus(http.StatusCreated).
		JSON[exportResponse]()
	if export.RowCount != 1 || export.DownloadToken == "" {
		t.Fatalf("exportación de A debe contener 1 evento y token: %+v", export)
	}
	downloadURL := fmt.Sprintf("/legal/acceptances/exports/%d/download?token=%s", export.ID, export.DownloadToken)
	download := client.ActingAs(&superadmin).Get(downloadURL).AssertStatus(http.StatusOK)
	if got := download.Header.Get("X-Evidence-SHA256"); got != export.SHA256 {
		t.Fatalf("checksum de exportación no coincide: %q", got)
	}
	if body := download.Body; !containsAll(body, `"organization_id":`, `"event_type":"contractual_terms"`) {
		t.Fatalf("descarga no contiene evidencia esperada: %s", body[:min(200, len(body))])
	}
	// Token de un solo uso.
	client.ActingAs(&superadmin).Get(downloadURL).AssertStatus(http.StatusForbidden)

	// Usuario de organización no puede exportar.
	client.ActingAs(&adminB).PostJSON("/legal/acceptances/export", map[string]any{"organization_id": orgB.ID}).
		AssertStatus(http.StatusForbidden)
}

func TestLegalAcceptanceRetentionAnonymizesWithoutBreakingHistory(t *testing.T) {
	client := tests.New(t)
	_, admin := legalAcceptanceOrgAdmin(t, client, "organizacion-retention")
	version := legalAcceptanceVersion(t, client, "DOC-TEST-PRIVACY", "0.1-fixture", "Aviso de privacidad ficticio")
	client.ActingAs(&admin).PostJSON("/legal/acceptances", legalPayload(version, models.EventMarketingConsent, "r-1")).AssertStatus(http.StatusCreated)

	events, err := model.Query[models.LegalAcceptanceEvent]().Get(client.Context())
	if err != nil || len(events) != 1 {
		t.Fatalf("evento esperado: %v", err)
	}
	originalHash := events[0].IntegrityHash

	// Sin política aplicada no se elimina nada.
	if _, err := legalacceptance.ApplyAnonymization(client.Context(), legalacceptance.RetentionPolicy{RetentionDays: 30, Apply: false}, admin.ID, "127.0.0.1"); err == nil {
		t.Fatal("la política sin Apply no debe ejecutar eliminación")
	}

	// Envejecer el evento dentro de mantenimiento controlado y aplicar la política.
	old := time.Now().UTC().AddDate(0, 0, -60).Truncate(time.Microsecond)
	err = db.Transaction(client.Context(), func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "SET LOCAL legal.acceptance.maintenance = 'on'"); err != nil {
			return err
		}
		return model.Update(ctx, &events[0], db.Values{"occurred_at": old})
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := legalacceptance.ApplyAnonymization(client.Context(), legalacceptance.RetentionPolicy{RetentionDays: 30, Apply: true}, admin.ID, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	afterward, err := model.Query[models.LegalAcceptanceEvent]().Find(client.Context(), events[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterward.AnonymizedAt == nil || afterward.ActorUserID != nil || afterward.IPTruncated != nil || afterward.UAFamily != nil {
		t.Fatalf("el evento debe estar anonimizado: %+v", afterward)
	}
	if afterward.IntegrityHash != originalHash || !afterward.OccurredAt.Equal(old) {
		t.Fatal("la anonimización debe conservar hash e instante del evento")
	}
}

func containsAll(haystack string, needles ...string) bool {
	for _, needle := range needles {
		found := false
		for i := 0; i+len(needle) <= len(haystack); i++ {
			if haystack[i:i+len(needle)] == needle {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
