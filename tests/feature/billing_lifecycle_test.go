package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func timePtr(v time.Time) *time.Time { return &v }

func TestOrganizationSubscriptionCapacityAndCancellationRoutes(t *testing.T) {
	client := tests.New(t)
	org, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, org)
	start := time.Date(2027, time.January, 15, 12, 0, 0, 0, time.UTC)
	sub := models.Subscription{
		OrganizationID: org.ID, Status: models.SubscriptionActive, CutoffDay: 1,
		BillingAnchor: models.AnchorContractAnniv, ContractStartedOn: &start,
		ContractEndsOn: timePtr(start.AddDate(0, 1, 0)), BillingStartsOn: &start,
		RenewalMode: models.RenewalExpressOnly,
	}
	if err := model.Create(client.Context(), &sub); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/organization/subscription").AssertOK().AssertInertia("Organization/Subscription")

	client.ActingAs(&admin).Post("/organization/subscription/capacity/expand", url.Values{
		"delta": {"2"}, "reason": {"ampliación"}, "idempotency_key": {"web-expand-1"},
	}).AssertRedirect("/organization/subscription")
	fresh, _ := model.Query[models.Subscription]().Find(client.Context(), sub.ID)
	if fresh.AdditionalCapacity != 2 {
		t.Fatalf("capacidad adicional = %d", fresh.AdditionalCapacity)
	}
	client.ActingAs(&admin).Post("/organization/subscription/cancel", url.Values{
		"reason": {"fin"}, "idempotency_key": {"web-cancel-1"},
	}).AssertRedirect("/organization/subscription")
	fresh, _ = model.Query[models.Subscription]().Find(client.Context(), sub.ID)
	if fresh.CancellationRequestedAt == nil || fresh.CancellationEffectiveOn == nil {
		t.Fatal("cancelación programada no registrada")
	}
	if fresh.Status != models.SubscriptionActive {
		t.Fatal("cancelación no debe deshabilitar inmediatamente")
	}
	client.ActingAs(&admin).Post("/organization/subscription/cancel/withdraw", url.Values{
		"reason": {"arrepentimiento"}, "idempotency_key": {"web-withdraw-1"},
	}).AssertRedirect("/organization/subscription")
	fresh, _ = model.Query[models.Subscription]().Find(client.Context(), sub.ID)
	if fresh.CancellationEffectiveOn != nil {
		t.Fatal("retiro de cancelación no limpió fecha")
	}
}

func TestAdminBillingPaymentReconcileAdjustmentAndExportRoutes(t *testing.T) {
	client := tests.New(t)
	superadmin := client.Create(factories.User.State(factories.Superadmin))
	otherAdmin := client.Create(factories.User.State(factories.Superadmin))
	org, _ := createOrganizationBase(t, client)
	start := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)
	sub := models.Subscription{
		OrganizationID: org.ID, Status: models.SubscriptionActive, CutoffDay: 1,
		BillingAnchor: models.AnchorContractAnniv, ContractStartedOn: &start,
		ContractEndsOn: timePtr(start.AddDate(0, 1, 0)), BillingStartsOn: &start,
		RenewalMode: models.RenewalExpressOnly,
	}
	if err := model.Create(client.Context(), &sub); err != nil {
		t.Fatal(err)
	}
	period := models.BillingPeriod{SubscriptionID: sub.ID, StartsOn: start, EndsOn: start.AddDate(0, 1, -1), Status: models.BillingPeriodClosed}
	if err := model.Create(client.Context(), &period); err != nil {
		t.Fatal(err)
	}
	record := models.BillingRecord{
		BillingPeriodID: period.ID, BillableMembers: 15, PricePerMember: 10000,
		Amount: 150000, NetAmount: 150000, TotalAmount: 150000, Currency: "PYG",
		RecordKind: models.BillingRecordKindRegular, FiscalDocumentStatus: models.FiscalNotApplicableInternal,
		Status: models.BillingRecordIssued, IsInternal: true,
	}
	if err := model.Create(client.Context(), &record); err != nil {
		t.Fatal(err)
	}
	acting := client.ActingAs(&superadmin)
	acting.Get("/admin/billing/rules").AssertOK()
	regular := client.Create(factories.User)
	client.ActingAs(&regular).Post("/admin/billing/exports", url.Values{"organization_id": {fmt.Sprint(org.ID)}}).AssertForbidden()

	acting.Post(fmt.Sprintf("/admin/billing/%d/payments", record.ID), url.Values{
		"amount": {"150000"}, "paid_on": {"2026-02-01"}, "method": {models.PaymentTransfer},
		"reference": {"TRX-WEB-1"}, "idempotency_key": {"web-pay-1"},
	}).AssertRedirect("/admin/billing")
	acting.Post(fmt.Sprintf("/admin/billing/%d/payments", record.ID), url.Values{
		"amount": {"150000"}, "paid_on": {"2026-02-01"}, "method": {models.PaymentTransfer},
		"reference": {"TRX-WEB-1"}, "idempotency_key": {"web-pay-dup"},
	}).AssertStatus(http.StatusConflict)
	payment, err := model.Query[models.Payment]().WhereEq("billing_record_id", record.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	acting.Post(fmt.Sprintf("/admin/billing/payments/%d/reconcile", payment.ID), url.Values{}).AssertRedirect("/admin/billing")
	acting.Post(fmt.Sprintf("/admin/billing/payments/%d/reverse", payment.ID), url.Values{"reason": {"error"}}).AssertRedirect("/admin/billing")
	acting.Post(fmt.Sprintf("/admin/billing/%d/adjustments", record.ID), url.Values{
		"kind": {models.AdjustmentDebit}, "net_amount": {"1000"}, "tax_amount": {"0"},
		"total_amount": {"1000"}, "reason": {"ajuste"}, "idempotency_key": {"web-adj-1"},
	}).AssertRedirect("/admin/billing")

	res := acting.Post("/admin/billing/exports", url.Values{"organization_id": {fmt.Sprint(org.ID)}}).AssertStatus(http.StatusCreated)
	var body struct {
		DownloadToken string `json:"download_token"`
		ID            int64  `json:"id"`
		RowCount      int    `json:"row_count"`
	}
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body.DownloadToken == "" || body.RowCount != 1 {
		t.Fatalf("exportación inesperada: %+v", body)
	}
	url := fmt.Sprintf("/admin/billing/exports/%d/download?token=%s", body.ID, body.DownloadToken)
	acting.Get(url).AssertOK()
	acting.Get(url).AssertStatus(http.StatusForbidden)
	client.ActingAs(&otherAdmin).Get(url).AssertStatus(http.StatusForbidden)
}
