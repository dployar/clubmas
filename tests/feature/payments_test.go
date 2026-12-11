package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSuperadminRegistersManualPayment(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Superadmin))

	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa pago",
		LegalName:       "Empresa Pago SA",
		TaxID:           "800-999999-9",
		ContactName:     "Admin",
		Email:           "pago@example.com",
		Phone:           "0981000000",
		Status:          models.OrganizationActive,
		EnrollmentToken: "token-pago",
	}
	if err := model.Create(client.Context(), &organization); err != nil {
		t.Fatal(err)
	}
	subscription := models.Subscription{OrganizationID: organization.ID, Status: models.SubscriptionActive, CutoffDay: 1}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	period := models.BillingPeriod{SubscriptionID: subscription.ID, StartsOn: start, EndsOn: start.AddDate(0, 1, -1), Status: models.BillingPeriodClosed}
	if err := model.Create(client.Context(), &period); err != nil {
		t.Fatal(err)
	}
	record := models.BillingRecord{BillingPeriodID: period.ID, BillableMembers: 10, PricePerMember: 10000, Amount: 100000, IsInternal: true}
	if err := model.Create(client.Context(), &record); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/facturacion/%d/pagos", record.ID), url.Values{
			"amount":       {"100000"},
			"paid_on":      {"2026-12-05"},
			"method":       {models.PaymentTransfer},
			"receipt_path": {"comprobantes/pago-1.pdf"},
		}).AssertRedirect("/admin/facturacion")

	payment, err := model.Query[models.Payment]().WhereEq("billing_record_id", record.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if payment.Amount != 100000 || payment.Method != models.PaymentTransfer {
		t.Fatalf("pago inesperado: %+v", payment)
	}
	if payment.ReceiptPath == nil || *payment.ReceiptPath != "comprobantes/pago-1.pdf" {
		t.Fatal("el pago debe guardar el comprobante")
	}

	client.ActingAs(&admin).Get("/admin/facturacion").AssertOK().AssertInertia("Admin/Billing/Index")
}
