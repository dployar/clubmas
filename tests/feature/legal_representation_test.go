package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestContractualRepresentationMustBeExplicitlyAuthorizedAndRevocable(t *testing.T) {
	client := tests.New(t)
	org, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, org)
	superadmin := client.Create(factories.User.State(factories.Superadmin))
	version := createLegalFixtureVersion(t, client, "DOC-TEST-TERMS", "0.1-fixture", "Texto contractual ficticio", models.ChangeMaterial, true)

	// org_admin sin autorización explícita no representa contractualmente.
	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(version, models.EventContractualTerms, "no-rep")).
		AssertStatus(http.StatusForbidden)

	// Un administrador de organización no puede autoasignarse por la ruta admin.
	client.ActingAs(&admin).PostJSON("/admin/representations", map[string]any{
		"user_id": admin.ID, "organization_id": org.ID, "scope": "contractual",
	}).AssertStatus(http.StatusForbidden)

	// Autoasignación de superadmin rechazada.
	client.ActingAs(&superadmin).PostJSON("/admin/representations", map[string]any{
		"user_id": superadmin.ID, "organization_id": org.ID, "scope": "contractual",
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Superadmin autoriza explícitamente al org_admin.
	res := client.ActingAs(&superadmin).PostJSON("/admin/representations", map[string]any{
		"user_id": admin.ID, "organization_id": org.ID, "scope": "contractual",
		"reason": "delegación para contrato",
	}).AssertStatus(http.StatusCreated)
	var rep struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(res.Body), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.ID == 0 {
		t.Fatal("no se creó la representación")
	}

	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(version, models.EventContractualTerms, "with-rep")).
		AssertStatus(http.StatusCreated)
	eventCount, _ := model.Query[models.LegalAcceptanceEvent]().WhereEq("event_type", models.EventContractualTerms).Count(client.Context())
	if eventCount != 1 {
		t.Fatalf("eventos contractuales = %d", eventCount)
	}

	// Revocar no invalida retroactivamente la aceptación legítima.
	client.ActingAs(&superadmin).PostJSON(fmt.Sprintf("/admin/representations/%d/revoke", rep.ID), map[string]any{"reason": "fin de delegación"}).
		AssertStatus(http.StatusOK)
	old, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("idempotency_key", "with-rep").First(client.Context())
	if err != nil || old.RepresentationCapacity == nil || *old.RepresentationCapacity != models.CapacityAuthorizedRepresentative {
		t.Fatalf("evidencia histórica alterada: %+v err=%v", old, err)
	}
	version2 := createLegalFixtureVersion(t, client, "DOC-TEST-TERMS", "0.2-fixture", "Texto contractual nuevo", models.ChangeMaterial, true)
	client.ActingAs(&admin).PostJSON("/legal/acceptances", acceptPayload(version2, models.EventContractualReacceptance, "after-revoke")).
		AssertStatus(http.StatusForbidden)
}
