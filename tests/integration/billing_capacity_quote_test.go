package unit_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/billing"
	"app/services/legalacceptance"
	"app/services/representation"
	"app/tests"
)

func TestBillingCapacityQuoteConfirmation(t *testing.T) {
	for _, annual := range []bool{false, true} {
		name := "monthly"
		if annual {
			name = "annual"
		}
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			_, _, sub := lifecycleFixture(t, client, "Cotización ficticia", 14)
			actor := client.Create(factories.User)
			outsider := client.Create(factories.User)
			start := *sub.ContractStartedOn
			at := start.AddDate(0, 0, 2)
			end := start.AddDate(0, 1, 0)
			interval := models.BillingIntervalMonthly
			var prepaid *time.Time
			if annual {
				at = start.AddDate(0, 2, 2)
				end = start.AddDate(1, 0, 0)
				interval = models.BillingIntervalAnnual
				prepaid = &start
			}
			if err := model.Update(ctx, &sub, db.Values{
				"contract_ends_on": end, "commercial_acceptance_at": start,
				"billing_interval": interval, "annual_prepaid_at": prepaid,
				"billing_starts_on": start.Add(-24 * time.Hour),
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := billing.QuoteCapacity(ctx, &sub, &actor, 5, "", at); !errors.Is(err, billing.ErrCapacityBillingPermission) {
				t.Fatalf("cotización sin permiso económico: %v", err)
			}
			platform := client.Create(factories.User.State(factories.Superadmin))
			for _, user := range []models.User{actor, outsider} {
				_, err := representation.Grant(ctx, representation.GrantInput{
					UserID: user.ID, OrganizationID: &sub.OrganizationID, Scope: billing.CapacityBillingScope, GrantedAt: start,
				}, &platform, "")
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := billing.QuoteCapacity(ctx, &sub, &actor, 5, "", at); !errors.Is(err, billing.ErrInvalidTransition) {
				t.Fatalf("cotización sin aceptación: %v", err)
			}
			approvedBy := "fixture"
			text := "Contrato ficticio de ampliación"
			version := models.LegalDocumentVersion{
				DocumentID: "fixture-quote", Slug: "fixture-quote", Version: "1", PresentedText: text,
				SHA256: legalacceptance.SHA256Text(text), Language: "es", EffectiveFrom: start.Add(-time.Hour),
				ChangeClassification: models.ChangeMaterial, Approved: true, ApprovedBy: &approvedBy, ApprovedAt: &start,
			}
			if err := model.Create(ctx, &version); err != nil {
				t.Fatal(err)
			}
			capacity := models.CapacityAuthorizedRepresentative
			event := models.LegalAcceptanceEvent{
				EventType: models.EventSubscriptionContract, DocumentVersionID: version.ID, ActorUserID: &actor.ID,
				OrganizationID: &sub.OrganizationID, RepresentationCapacity: &capacity, OccurredAt: start,
				PresentedTextSHA256: version.SHA256, AcceptanceMethod: models.MethodExplicitCheckbox,
				EvidenceRef: "fixture-quote", IntegrityHash: version.SHA256,
			}
			if err := model.Create(ctx, &event); err != nil {
				t.Fatal(err)
			}
			if _, err := billing.QuoteCapacity(ctx, &sub, &actor, 5, "", at); !errors.Is(err, billing.ErrRulePending) {
				t.Fatalf("cotización sin IVA aprobado: %v", err)
			}
			approveRule(t, ctx, models.RuleTaxRatePercent, int64Ptr(10), nil, start)
			if annual {
				period, err := billing.OpenPeriod(ctx, &sub, at)
				if err != nil {
					t.Fatal(err)
				}
				base, err := billing.ClosePeriod(ctx, period.ID, at)
				if err != nil || base == nil || base.NetAmount != 1620000 || base.TotalAmount != 1782000 {
					t.Fatalf("prepago anual base: %+v %v", base, err)
				}
			}
			quote, err := billing.QuoteCapacity(ctx, &sub, &actor, 5, "", at)
			if err != nil {
				t.Fatal(err)
			}
			net, tax, months := int64(50000), int64(5000), 1
			if annual {
				net, tax, months = 450000, 45000, 10
			}
			if quote.Net != net || quote.Tax != tax || quote.Total != net+tax || quote.Months != months ||
				quote.Current != 15 || quote.Available != 1 || quote.NewCapacity != 20 || quote.MonthlyNet != 200000 {
				t.Fatalf("cotización incorrecta: %+v", quote)
			}
			for _, input := range []struct {
				actor *models.User
				id    string
				when  time.Time
			}{
				{&actor, quote.ID + "x", at},
				{&outsider, quote.ID, at},
				{&actor, quote.ID, quote.ExpiresAt},
			} {
				if err := billing.ConfirmCapacityQuote(ctx, &sub, input.actor, input.id, input.when, ""); !errors.Is(err, billing.ErrCapacityQuote) {
					t.Fatalf("confirmación inválida: %v", err)
				}
			}
			fresh, err := model.Query[models.Subscription]().Find(ctx, sub.ID)
			if err != nil || fresh.AdditionalCapacity != 0 {
				t.Fatalf("la cotización sola cambió capacidad: %+v %v", fresh, err)
			}
			if _, err := billing.QuoteCapacity(ctx, &fresh, &actor, 5, "", at); err != nil {
				t.Fatalf("cotización con suscripción recargada: %v (estado %s, inicio %v, fin %v, aceptación %v, instante %v; aceptación registrada %v)", err,
					fresh.Status, fresh.ContractStartedOn, fresh.ContractEndsOn, fresh.CommercialAcceptanceAt, at, event.OccurredAt)
			}
			stale, err := billing.QuoteCapacity(ctx, &sub, &actor, 1, "", at)
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				if err := billing.ConfirmCapacityQuote(ctx, &sub, &actor, quote.ID, at, ""); err != nil {
					t.Fatal(err)
				}
			}
			if err := billing.ConfirmCapacityQuote(ctx, &sub, &actor, stale.ID, at, ""); !errors.Is(err, billing.ErrCapacityQuote) {
				t.Fatalf("cotización anterior al cambio de capacidad: %v", err)
			}
			fresh, err = model.Query[models.Subscription]().Find(ctx, sub.ID)
			if err != nil || fresh.AdditionalCapacity != 5 {
				t.Fatalf("confirmación duplicada: %+v %v", fresh, err)
			}
			changed, err := billing.QuoteCapacity(ctx, &fresh, &actor, 1, "", at)
			if err != nil {
				t.Fatal(err)
			}
			ruleChange := at.Add(time.Minute)
			approveRule(t, ctx, models.RuleTaxRatePercent, int64Ptr(5), nil, ruleChange)
			if err := billing.ConfirmCapacityQuote(ctx, &fresh, &actor, changed.ID, ruleChange, ""); !errors.Is(err, billing.ErrCapacityQuote) {
				t.Fatalf("cotización con impuestos modificados: %v", err)
			}
			_, _, other := lifecycleFixture(t, client, "Otro tenant ficticio", 0)
			if err := billing.ConfirmCapacityQuote(ctx, &other, &actor, changed.ID, ruleChange, ""); !errors.Is(err, billing.ErrCapacityBillingPermission) {
				t.Fatalf("confirmación desde otra organización: %v", err)
			}

			if !annual {
				period, err := billing.OpenPeriod(ctx, &fresh, at)
				if err != nil {
					t.Fatal(err)
				}
				record, err := billing.ClosePeriod(ctx, period.ID, *fresh.ContractEndsOn)
				if err != nil || record == nil || record.Status == models.BillingRecordIssued {
					t.Fatalf("el cierre emitió un importe con alícuota distinta: %+v %v", record, err)
				}
			}

		})
	}
}
