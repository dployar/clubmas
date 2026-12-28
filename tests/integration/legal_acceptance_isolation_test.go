package unit_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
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

func grantLegalRepresentation(t *testing.T, client *laraveltest.Client, userID, orgID int64) {
	t.Helper()
	grantedAt := time.Now().UTC().Add(-time.Hour)
	org := orgID
	row := models.ContractualRepresentation{
		UserID: userID, OrganizationID: &org, Scope: "contractual",
		GrantedBy: userID, GrantedAt: grantedAt,
	}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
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
	grantLegalRepresentation(t, client, adminA.ID, orgA.ID)
	grantLegalRepresentation(t, client, adminB.ID, orgB.ID)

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

	// Un miembro sin rol administrativo solo ve su propio historial, no la
	// evidencia contractual del administrador del tenant.
	memberRole, err := model.Query[models.Role]().WhereEq("name", "member_test").First(client.Context())
	if db.IsNotFound(err) {
		memberRole = models.Role{Name: "member_test", Label: "Miembro de prueba"}
		if err := model.Create(client.Context(), &memberRole); err != nil {
			t.Fatal(err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	member := client.Create(factories.User)
	orgAID := orgA.ID
	if err := model.Create(client.Context(), &models.UserRole{
		UserID: member.ID, RoleID: memberRole.ID, OrganizationID: &orgAID,
	}); err != nil {
		t.Fatal(err)
	}
	memberHistory := client.ActingAs(&member).Get("/legal/acceptances/history").AssertStatus(http.StatusOK)
	if containsAll(memberHistory.Body, `"event_type":"contractual_terms"`) {
		t.Fatalf("el miembro no debe ver evidencia de otro actor: %s", memberHistory.Body)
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
	org, admin := legalAcceptanceOrgAdmin(t, client, "organizacion-retention")
	version := legalAcceptanceVersion(t, client, "DOC-TEST-PRIVACY", "0.1-fixture", "Aviso de privacidad ficticio")

	old := time.Now().UTC().AddDate(0, 0, -60).Truncate(time.Microsecond)
	key := "r-1"
	scope := models.ConsentMarketing
	role := "org_admin"
	orgID := org.ID
	hash := legalacceptance.ChainHash("genesis", models.EventMarketingConsent, version.ID,
		orgID, 0, version.SHA256, scope, key, old.Format(time.RFC3339Nano))
	event := models.LegalAcceptanceEvent{
		EventType:           models.EventMarketingConsent,
		DocumentVersionID:   version.ID,
		ActorUserID:         &admin.ID,
		OrganizationID:      &orgID,
		RoleAtEvent:         &role,
		OccurredAt:          old,
		PresentedTextSHA256: version.SHA256,
		IdempotencyKey:      &key,
		ConsentScope:        &scope,
		AcceptanceMethod:    models.MethodExplicitCheckbox,
		EvidenceRef:         fmt.Sprintf("legal:%d:%s", version.ID, hash[:16]),
		IPTruncated:         legalacceptance.TruncateIP("203.0.113.10"),
		IntegrityHash:       hash,
	}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatal(err)
	}
	if err := legalacceptance.VerifyChain(client.Context(), []models.LegalAcceptanceEvent{event}); err != nil {
		t.Fatalf("cadena inicial inválida: %v", err)
	}
	originalHash := event.IntegrityHash

	// Sin política aplicada no se elimina nada.
	if _, err := legalacceptance.ApplyAnonymization(client.Context(), legalacceptance.RetentionPolicy{RetentionDays: 30, Apply: false}, admin.ID, "127.0.0.1"); err == nil {
		t.Fatal("la política sin Apply no debe ejecutar eliminación")
	}

	if _, err := legalacceptance.ApplyAnonymization(client.Context(), legalacceptance.RetentionPolicy{RetentionDays: 30, Apply: true}, admin.ID, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	afterward, err := model.Query[models.LegalAcceptanceEvent]().Find(client.Context(), event.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterward.AnonymizedAt == nil || afterward.ActorUserID != nil || afterward.IPTruncated != nil || afterward.UAFamily != nil {
		t.Fatalf("el evento debe estar anonimizado: %+v", afterward)
	}
	if afterward.IntegrityHash != originalHash || !afterward.OccurredAt.Equal(old) {
		t.Fatal("la anonimización debe conservar hash e instante del evento")
	}
	if err := legalacceptance.VerifyChain(client.Context(), []models.LegalAcceptanceEvent{afterward}); err != nil {
		t.Fatalf("la cadena debe seguir siendo verificable tras anonimizar: %v", err)
	}
}

func TestLegalRetentionMaintenanceCannotAlterEvidence(t *testing.T) {
	client := tests.New(t)
	org, admin := legalAcceptanceOrgAdmin(t, client, "organizacion-maintenance")
	version := legalAcceptanceVersion(t, client, "DOC-TEST-PRIVACY", "0.1-fixture", "Aviso de privacidad ficticio")
	client.ActingAs(&admin).PostJSON("/legal/acceptances", legalPayload(version, models.EventMarketingConsent, "m-1")).AssertStatus(http.StatusCreated)

	event, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("organization_id", org.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	old := event.OccurredAt
	err = db.Transaction(client.Context(), func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "SET LOCAL legal.acceptance.maintenance = 'on'"); err != nil {
			return err
		}
		return model.Update(ctx, &event, db.Values{"occurred_at": old.Add(-time.Hour)})
	})
	if err == nil {
		t.Fatal("mantenimiento no puede alterar occurred_at")
	}
	err = db.Transaction(client.Context(), func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "SET LOCAL legal.acceptance.maintenance = 'on'"); err != nil {
			return err
		}
		_, err := db.Exec(ctx, "DELETE FROM legal_acceptance_events WHERE id = ?", event.ID)
		return err
	})
	if err == nil {
		t.Fatal("los eventos no pueden eliminarse desde la aplicación")
	}
	count, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("id", event.ID).Count(client.Context())
	if err != nil || count != 1 {
		t.Fatalf("el evento debe permanecer íntegro: count=%d err=%v", count, err)
	}
}

func TestLegalAcceptanceConcurrentIdempotencyAndUniqueness(t *testing.T) {
	client := tests.New(t)
	org, admin := legalAcceptanceOrgAdmin(t, client, "organizacion-concurrente")
	version := legalAcceptanceVersion(t, client, "DOC-TEST-TERMS", "0.1-fixture", "Texto contractual ficticio")
	grantLegalRepresentation(t, client, admin.ID, org.ID)
	orgID := org.ID
	actorID := admin.ID
	role := "org_admin"

	// Dos solicitudes simultáneas con la misma clave producen un solo evento.
	key := "concurrent-key"
	type outcome struct {
		event *models.LegalAcceptanceEvent
		idem  bool
		err   error
	}
	results := make(chan outcome, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := db.Concurrent(client.Context())
			ev, idem, err := legalacceptance.Record(ctx, legalacceptance.RecordInput{
				DocumentID:          version.DocumentID,
				Version:             version.Version,
				EventType:           models.EventContractualTerms,
				PresentedTextSHA256: version.SHA256,
				ActorUserID:         &actorID,
				OrganizationID:      &orgID,
				RoleAtEvent:         &role,
				Representation:      models.CapacityAuthorizedRepresentative,
				AcceptanceMethod:    models.MethodExplicitCheckbox,
				IdempotencyKey:      &key,
			})
			results <- outcome{ev, idem, err}
		}()
	}
	wg.Wait()
	close(results)
	var firstID int64
	idempotentCount := 0
	for out := range results {
		if out.err != nil {
			t.Fatalf("replay concurrente falló: %v", out.err)
		}
		if out.event == nil {
			t.Fatal("evento esperado")
		}
		if firstID == 0 {
			firstID = out.event.ID
		} else if out.event.ID != firstID {
			t.Fatal("la misma clave devolvió eventos distintos")
		}
		if out.idem {
			idempotentCount++
		}
	}
	if idempotentCount != 1 {
		t.Fatalf("exactamente una respuesta debe ser idempotente: %d", idempotentCount)
	}
	count, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("organization_id", orgID).Count(client.Context())
	if err != nil || count != 1 {
		t.Fatalf("debe existir un solo evento: count=%d err=%v", count, err)
	}

	// Claves distintas para la misma aceptación contractual: la unicidad de DB
	// impide duplicar y devuelve conflicto, no 500.
	version2 := legalAcceptanceVersion(t, client, "DOC-TEST-CONTRACT-2", "0.1-fixture", "Segundo texto contractual ficticio")
	keys := []string{"race-a", "race-b"}
	conflictResults := make(chan outcome, 2)
	for _, k := range keys {
		k := k
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := db.Concurrent(client.Context())
			ev, _, err := legalacceptance.Record(ctx, legalacceptance.RecordInput{
				DocumentID:          version2.DocumentID,
				Version:             version2.Version,
				EventType:           models.EventSubscriptionContract,
				PresentedTextSHA256: version2.SHA256,
				ActorUserID:         &actorID,
				OrganizationID:      &orgID,
				RoleAtEvent:         &role,
				Representation:      models.CapacityAuthorizedRepresentative,
				AcceptanceMethod:    models.MethodExplicitCheckbox,
				IdempotencyKey:      &k,
			})
			conflictResults <- outcome{ev, false, err}
		}()
	}
	wg.Wait()
	close(conflictResults)
	successes := 0
	conflicts := 0
	for out := range conflictResults {
		switch {
		case out.err == nil:
			successes++
		case errors.Is(out.err, legalacceptance.ErrContractualDuplicate):
			conflicts++
		default:
			t.Fatalf("error inesperado: %v", out.err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("esperado 1 éxito y 1 conflicto: success=%d conflict=%d", successes, conflicts)
	}
}

func TestLegalAcceptanceIdempotencyCannotLeakAcrossActors(t *testing.T) {
	client := tests.New(t)
	orgA, adminA := legalAcceptanceOrgAdmin(t, client, "organizacion-key-a")
	orgB, adminB := legalAcceptanceOrgAdmin(t, client, "organizacion-key-b")
	version := legalAcceptanceVersion(t, client, "DOC-TEST-PRIVACY", "0.1-fixture", "Aviso de privacidad ficticio")

	client.ActingAs(&adminA).PostJSON("/legal/acceptances", legalPayload(version, models.EventPrivacyNotice, "shared-key")).AssertStatus(http.StatusCreated)
	client.ActingAs(&adminB).PostJSON("/legal/acceptances", legalPayload(version, models.EventPrivacyNotice, "shared-key")).AssertStatus(http.StatusUnprocessableEntity)

	countA, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("organization_id", orgA.ID).Count(client.Context())
	if err != nil || countA != 1 {
		t.Fatalf("solo debe existir el evento original de A: count=%d err=%v", countA, err)
	}
	countB, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("organization_id", orgB.ID).Count(client.Context())
	if err != nil || countB != 0 {
		t.Fatalf("B no debe recibir ni crear evidencia con la clave de A: count=%d err=%v", countB, err)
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
