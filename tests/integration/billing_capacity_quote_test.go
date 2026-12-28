package unit_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/billing"
	"app/services/legalacceptance"
	"app/services/memberships"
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
			_, program, sub := lifecycleFixture(t, client, "Cotización ficticia", 14)
			actor := client.Create(factories.User)
			outsider := client.Create(factories.User)
			start := *sub.ContractStartedOn
			at := start.AddDate(0, 0, 2)
			interval := models.BillingIntervalMonthly
			if annual {
				at = start.AddDate(0, 2, 2)
				interval = models.BillingIntervalAnnual
			}
			platform := client.Create(factories.User.State(factories.Superadmin))
			trialStart := start.Add(-30 * 24 * time.Hour)
			client.TravelTo(trialStart)
			if err := model.Update(ctx, &sub, db.Values{
				"status": models.SubscriptionPending, "contract_started_on": nil,
				"contract_ends_on": nil, "billing_starts_on": nil, "billing_interval": interval,
			}); err != nil {
				t.Fatal(err)
			}
			if err := billing.EnableTrial(ctx, &sub, &platform, ""); err != nil {
				t.Fatal(err)
			}
			if sub.TrialEndsAt == nil || !sub.TrialEndsAt.Equal(start) {
				t.Fatalf("vencimiento de la prueba: %v", sub.TrialEndsAt)
			}
			if _, err := billing.QuoteCapacity(ctx, &sub, &actor, 5, "", at); !errors.Is(err, billing.ErrCapacityBillingPermission) {
				t.Fatalf("cotización sin permiso económico: %v", err)
			}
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
				DocumentID: "fixture-quote", Slug: "contrato-suscripcion", Version: "1", PresentedText: text,
				SHA256: legalacceptance.SHA256Text(text), Language: "es", EffectiveFrom: start.Add(-time.Hour),
				ChangeClassification: models.ChangeMaterial, Approved: true, ApprovedBy: &approvedBy, ApprovedAt: &start,
			}
			if err := model.Create(ctx, &version); err != nil {
				t.Fatal(err)
			}
			signedAt := start.Add(-time.Minute)
			client.TravelTo(signedAt)
			if err := billing.AcceptCommercial(ctx, &sub, &platform, ""); !errors.Is(err, billing.ErrInvalidTransition) {
				t.Fatalf("activación sin aceptación: %v", err)
			}
			if _, err := representation.Grant(ctx, representation.GrantInput{
				UserID: actor.ID, OrganizationID: &sub.OrganizationID, Scope: models.EventSubscriptionContract, GrantedAt: signedAt,
			}, &platform, ""); err != nil {
				t.Fatal(err)
			}
			event, _, err := legalacceptance.Record(ctx, legalacceptance.RecordInput{
				DocumentID: version.DocumentID, Version: version.Version,
				EventType: models.EventSubscriptionContract, PresentedTextSHA256: version.SHA256,
				ActorUserID: &actor.ID, OrganizationID: &sub.OrganizationID,
				Representation: models.CapacityAuthorizedRepresentative, AcceptanceMethod: models.MethodExplicitCheckbox,
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := billing.AcceptCommercial(ctx, &sub, &platform, ""); err != nil {
				t.Fatal(err)
			}
			if sub.ContractStartedOn == nil || !sub.ContractStartedOn.Equal(start) {
				t.Fatalf("inicio pago: %v", sub.ContractStartedOn)
			}
			client.TravelTo(start)
			if annual {
				if err := billing.RecordAnnualPayment(ctx, &sub, &platform, ""); err != nil {
					t.Fatal(err)
				}
			}
			client.TravelTo(at)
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
				payment, err := billing.RecordPayment(ctx, base.ID, billing.PaymentInput{
					Amount: base.TotalAmount, PaidOn: start, Method: models.PaymentTransfer,
				}, &platform, start, "")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := billing.ReconcilePayment(ctx, payment.ID, &platform, start, ""); err != nil {
					t.Fatal(err)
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
			if !annual {
				boundaryQuote, err := billing.QuoteCapacity(ctx, &sub, &actor, 1, "", quote.PeriodEnd.Add(-time.Minute))
				if err != nil {
					t.Fatal(err)
				}
				if err := billing.ConfirmCapacityQuote(ctx, &sub, &actor, boundaryQuote.ID, quote.PeriodEnd, ""); !errors.Is(err, billing.ErrCapacityQuote) {
					t.Fatalf("cotización al cambiar de período: %v", err)
				}
			}
			snapshot := sub.TermsSnapshot
			terms := quote.Terms
			terms.PricePerMember += 1000
			if err := model.Update(ctx, &sub, db.Values{"terms_snapshot": terms.Snapshot()}); err != nil {
				t.Fatal(err)
			}
			if err := billing.ConfirmCapacityQuote(ctx, &sub, &actor, quote.ID, at, ""); !errors.Is(err, billing.ErrCapacityQuote) {
				t.Fatalf("cotización con precio modificado: %v", err)
			}
			if err := model.Update(ctx, &sub, db.Values{"terms_snapshot": *snapshot}); err != nil {
				t.Fatal(err)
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
			results := make(chan error, 2)
			for i := 0; i < 2; i++ {
				go func() {
					results <- billing.ConfirmCapacityQuote(db.Concurrent(ctx), &sub, &actor, quote.ID, at, "")
				}()
			}
			for i := 0; i < 2; i++ {
				if err := <-results; err != nil {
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
			_, _, other := lifecycleFixture(t, client, "Otro tenant ficticio", 0)
			if err := billing.ConfirmCapacityQuote(ctx, &other, &actor, quote.ID, at, ""); !errors.Is(err, billing.ErrCapacityBillingPermission) {
				t.Fatalf("confirmación desde otra organización: %v", err)
			}
			// Fill the existing and newly acquired capacity, then replace a
			// collaborator without buying a second time.
			var added []models.OrganizationMembership
			for i := 0; i < 7; i++ {
				member := models.OrganizationMembership{OrganizationID: sub.OrganizationID, BenefitProgramID: program.ID,
					Email: fmt.Sprintf("quote-new-%d@example.test", i), Status: models.MembershipPending}
				if err := model.Create(ctx, &member); err != nil {
					t.Fatal(err)
				}
				added = append(added, member)
			}
			for i := 0; i < 6; i++ {
				if err := memberships.Activate(ctx, &added[i], &actor, ""); err != nil {
					t.Fatal(err)
				}
			}
			if err := memberships.Activate(ctx, &added[6], &actor, ""); !errors.Is(err, billing.ErrCapacityExceeded) {
				t.Fatalf("alta por encima de la capacidad: %v", err)
			}
			if err := memberships.Deactivate(ctx, &added[0], &actor, ""); err != nil {
				t.Fatal(err)
			}
			if err := memberships.Activate(ctx, &added[6], &actor, ""); err != nil {
				t.Fatal(err)
			}
			chgs, err := model.Query[models.CapacityChange]().WhereEq("subscription_id", sub.ID).
				WhereEq("event_type", models.CapacityEventExpansion).Count(ctx)
			if err != nil || chgs != 1 {
				t.Fatalf("el reemplazo generó una ampliación: %d %v", chgs, err)
			}
			var billed models.BillingRecord
			if annual {
				changed, err := billing.QuoteCapacity(ctx, &fresh, &actor, 1, "", at)
				if err != nil {
					t.Fatal(err)
				}
				ruleChange := at.Add(time.Minute)
				approveRule(t, ctx, models.RuleTaxRatePercent, int64Ptr(5), nil, ruleChange)
				if err := billing.ConfirmCapacityQuote(ctx, &fresh, &actor, changed.ID, ruleChange, ""); !errors.Is(err, billing.ErrCapacityQuote) {
					t.Fatalf("cotización con impuestos modificados: %v", err)
				}
				billed, err = model.Query[models.BillingRecord]().WhereEq("record_kind", models.BillingRecordKindAnnualComplement).First(ctx)
				if err != nil || billed.TotalAmount != 495000 {
					t.Fatalf("complemento anual: %+v %v", billed, err)
				}
			} else {
				period, err := billing.OpenPeriod(ctx, &fresh, at)
				if err != nil {
					t.Fatal(err)
				}
				if err := billing.CloseDuePeriods(ctx, *fresh.ContractEndsOn); err != nil {
					t.Fatal(err)
				}
				record, err := model.Query[models.BillingRecord]().WhereEq("billing_period_id", period.ID).First(ctx)
				if err != nil || record.Status != models.BillingRecordIssued ||
					record.NetAmount != 200000 || record.TaxAmount != 20000 || record.TotalAmount != 220000 {
					t.Fatalf("el cierre mensual no conserva el importe autorizado: %+v %v", record, err)
				}
				billed = record
			}

			payment, err := billing.RecordPayment(ctx, billed.ID, billing.PaymentInput{
				Amount: billed.TotalAmount, PaidOn: at, Method: models.PaymentTransfer,
			}, &platform, at, "")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := billing.ReconcilePayment(ctx, payment.ID, &platform, at, ""); err != nil {
				t.Fatal(err)
			}
			if _, err := billing.ScheduleCapacityReduction(ctx, &fresh, 4, *fresh.ContractEndsOn, &actor, "fixture", nil, at, ""); err != nil {
				t.Fatal(err)
			}
			if _, err := billing.RequestCancellation(ctx, &fresh, &actor, "fixture", nil, at, ""); err != nil {
				t.Fatal(err)
			}
			if fresh.CancellationEffectiveOn == nil || !fresh.IsEnabled(at) {
				t.Fatal("la cancelación anticipó el fin del acceso")
			}
			if err := billing.ApplyDueLifecycleEvents(ctx, *fresh.CancellationEffectiveOn); err != nil {
				t.Fatal(err)
			}
			finished, err := model.Query[models.Subscription]().Find(ctx, sub.ID)
			if err != nil || finished.IsEnabled(*fresh.CancellationEffectiveOn) {
				t.Fatalf("la suscripción siguió habilitada al finalizar: %+v %v", finished, err)
			}
			if _, _, err := billing.GenerateBillingExport(ctx, platform.ID,
				billing.BillingExportFilter{OrganizationID: sub.OrganizationID}, ""); err != nil {
				t.Fatal(err)
			}
			if _, _, err := legalacceptance.GenerateExport(ctx, platform.ID,
				legalacceptance.ExportFilter{OrganizationID: &sub.OrganizationID}, ""); err != nil {
				t.Fatal(err)
			}

		})
	}
}
