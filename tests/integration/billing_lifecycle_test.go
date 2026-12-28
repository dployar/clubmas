package unit_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/services/billing"
	"app/services/legalacceptance"
	"app/services/representation"
	"app/tests"
)

func approveRule(t *testing.T, ctx context.Context, key string, intValue *int64, textValue *string, from time.Time) {
	t.Helper()
	by := "test-approver"
	at := from
	row := models.BillingRuleSetting{
		RuleKey: key, Status: models.BillingRuleApproved,
		IntegerValue: intValue, TextValue: textValue,
		ApprovedBy: &by, ApprovedAt: &at, EffectiveFrom: from,
	}
	if err := billing.ValidateRuleSetting(&row); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &row); err != nil {
		t.Fatal(err)
	}
}

func int64Ptr(v int64) *int64 { return &v }

func lifecycleFixture(t *testing.T, client *laraveltest.Client, name string, members int) (models.Organization, models.BenefitProgram, models.Subscription) {
	t.Helper()
	ctx := client.Context()
	org := models.Organization{
		Kind: models.OrganizationCompany, TradeName: name, LegalName: name + " SA",
		TaxID: "800-" + str.Random(6), ContactName: "Admin", Email: str.Random(8) + "@example.test",
		Phone: "0981000000", Status: models.OrganizationActive, EnrollmentToken: str.Random(24),
	}
	if err := model.Create(ctx, &org); err != nil {
		t.Fatal(err)
	}
	program := models.BenefitProgram{OrganizationID: org.ID, Kind: models.ProgramEmployees, Name: "Empleados"}
	if err := model.Create(ctx, &program); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)
	sub := models.Subscription{
		OrganizationID: org.ID, Status: models.SubscriptionActive, CutoffDay: 1,
		BillingInterval: models.BillingIntervalMonthly, BillingAnchor: models.AnchorContractAnniv,
		ContractStartedOn: &start, ContractEndsOn: timePtr(start.AddDate(0, 1, 0)),
		BillingStartsOn: &start, RenewalMode: models.RenewalExpressOnly,
	}
	if err := model.Create(ctx, &sub); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < members; i++ {
		m := models.OrganizationMembership{
			BenefitProgramID: program.ID, OrganizationID: org.ID,
			Email:  fmt.Sprintf("m%d-%s@example.test", i, str.Random(5)),
			Status: models.MembershipActive, ActivatedAt: &start,
		}
		if err := model.Create(ctx, &m); err != nil {
			t.Fatal(err)
		}
	}
	return org, program, sub
}

func timePtr(t time.Time) *time.Time { return &t }

func TestBillingTrialExactly30DaysAndNoAutomaticCharge(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	org := models.Organization{Kind: models.OrganizationCompany, TradeName: "Trial SA", LegalName: "Trial SA", TaxID: "800-123456-7", ContactName: "A", Email: "trial@example.test", Status: models.OrganizationActive, EnrollmentToken: "trial"}
	if err := model.Create(ctx, &org); err != nil {
		t.Fatal(err)
	}
	sub := models.Subscription{OrganizationID: org.ID, Status: models.SubscriptionPending, BillingAnchor: models.AnchorContractAnniv, RenewalMode: models.RenewalExpressOnly}
	if err := model.Create(ctx, &sub); err != nil {
		t.Fatal(err)
	}
	if err := billing.EnableTrial(ctx, &sub, nil, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	fresh, err := model.Query[models.Subscription]().Find(ctx, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.TrialStartedAt == nil || fresh.TrialEndsAt == nil || fresh.TrialEndsAt.Sub(*fresh.TrialStartedAt) != 30*24*time.Hour {
		t.Fatalf("prueba debe durar 30 días exactos: %+v", fresh)
	}
	after := fresh.TrialEndsAt.Add(time.Second)
	if fresh.EffectiveStatus(after) != models.SubscriptionExpired {
		t.Fatalf("estado efectivo vencido = %q", fresh.EffectiveStatus(after))
	}
	if err := billing.ApplyDueLifecycleEvents(ctx, after); err != nil {
		t.Fatal(err)
	}
	fresh, _ = model.Query[models.Subscription]().Find(ctx, sub.ID)
	if fresh.Status != models.SubscriptionSuspended {
		t.Fatalf("prueba vencida debe quedar suspendida sin cobro: %q", fresh.Status)
	}
	count, _ := model.Query[models.BillingRecord]().Count(ctx)
	if count != 0 {
		t.Fatalf("no debe generarse cargo automático al vencer prueba: %d", count)
	}
	// No se puede repetir prueba.
	if err := billing.EnableTrial(ctx, &fresh, nil, "127.0.0.1"); !errors.Is(err, billing.ErrInvalidTransition) {
		t.Fatalf("no debe permitir segunda prueba: %v", err)
	}
}

func TestBillingCapacityReusableExpansionAndReplacement(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	org, _, sub := lifecycleFixture(t, client, "Capacidad SA", 18)
	now := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)

	summary, err := billing.SubscriptionCapacitySummary(ctx, &sub, now)
	if err != nil {
		t.Fatal(err)
	}
	if summary.IncludedCapacity != 15 || summary.AdditionalCapacity != 0 || summary.ActiveMembers != 18 {
		t.Fatalf("resumen inicial inesperado: %+v", summary)
	}
	if err := billing.EnsureCapacityAvailable(ctx, org.ID, now); !errors.Is(err, billing.ErrCapacityExceeded) {
		t.Fatalf("capacidad completa debe bloquear alta: %v", err)
	}

	key := "expand-5"
	if _, _, err := billing.ExpandCapacity(ctx, &sub, 5, nil, "ampliación inicial", &key, now, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	sub, _ = model.Query[models.Subscription]().Find(ctx, sub.ID)
	summary, _ = billing.SubscriptionCapacitySummary(ctx, &sub, now)
	if summary.AdditionalCapacity != 5 || summary.TotalCapacity != 20 || summary.AvailableSlots != 2 {
		t.Fatalf("capacidad tras ampliación: %+v", summary)
	}

	// Dos altas usan plazas disponibles; la tercera requiere ampliar.
	program := models.BenefitProgram{}
	program, _ = model.Query[models.BenefitProgram]().WhereEq("organization_id", org.ID).First(ctx)
	for i := 0; i < 2; i++ {
		if err := billing.EnsureCapacityAvailable(ctx, org.ID, now); err != nil {
			t.Fatalf("debe haber plaza disponible: %v", err)
		}
		m := models.OrganizationMembership{BenefitProgramID: program.ID, OrganizationID: org.ID, Email: fmt.Sprintf("nuevo%d@example.test", i), Status: models.MembershipActive, ActivatedAt: &now}
		if err := model.Create(ctx, &m); err != nil {
			t.Fatal(err)
		}
	}
	if err := billing.EnsureCapacityAvailable(ctx, org.ID, now); !errors.Is(err, billing.ErrCapacityExceeded) {
		t.Fatalf("tercera alta debe requerir ampliación: %v", err)
	}
	key2 := "expand-1"
	if _, _, err := billing.ExpandCapacity(ctx, &sub, 1, nil, "ampliación necesaria", &key2, now, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	sub, _ = model.Query[models.Subscription]().Find(ctx, sub.ID)
	if err := billing.EnsureCapacityAvailable(ctx, org.ID, now); err != nil {
		t.Fatalf("con capacidad 21 debe permitir alta: %v", err)
	}
	third := models.OrganizationMembership{BenefitProgramID: program.ID, OrganizationID: org.ID, Email: "nuevo2@example.test", Status: models.MembershipActive, ActivatedAt: &now}
	if err := model.Create(ctx, &third); err != nil {
		t.Fatal(err)
	}

	period, err := billing.OpenPeriod(ctx, &sub, now)
	if err != nil {
		t.Fatal(err)
	}
	record, err := billing.ClosePeriod(ctx, period.ID, now.AddDate(0, 0, 20))
	if err != nil {
		t.Fatal(err)
	}
	if record.NetAmount != 210000 || record.TotalAmount != 210000 || record.BillableMembers != 21 {
		t.Fatalf("mensualidad neta esperada 210000 con 21 activos: %+v", record)
	}
	// Reemplazo: baja + alta en la misma capacidad no duplica cobro.
	if err := model.Update(ctx, &third, db.Values{"status": models.MembershipDeactivated}); err != nil {
		t.Fatal(err)
	}
	replacement := models.OrganizationMembership{BenefitProgramID: program.ID, OrganizationID: org.ID, Email: "reemplazo@example.test", Status: models.MembershipActive, ActivatedAt: &now}
	if err := model.Create(ctx, &replacement); err != nil {
		t.Fatal(err)
	}
	sub, _ = model.Query[models.Subscription]().Find(ctx, sub.ID)
	summary, _ = billing.SubscriptionCapacitySummary(ctx, &sub, now)
	if summary.AdditionalCapacity != 6 || summary.TotalCapacity != 21 || summary.ActiveMembers != 21 {
		t.Fatalf("reemplazo no debe alterar capacidad: %+v", summary)
	}
}

func TestBillingAnniversaryMonthEndLeapAndFebruary(t *testing.T) {
	loc, err := time.LoadLocation("America/Asuncion")
	if err != nil {
		t.Fatal(err)
	}
	anchor := time.Date(2026, time.January, 31, 0, 0, 0, 0, loc)
	sub := &models.Subscription{BillingAnchor: models.AnchorContractAnniv, ContractStartedOn: &anchor, BillingInterval: models.BillingIntervalMonthly}
	start, end, next := billing.SubscriptionPeriodWindow(sub, time.Date(2026, time.February, 10, 0, 0, 0, 0, loc))
	if start.Day() != 31 || start.Month() != time.January || end.Month() != time.February || end.Day() != 27 || next.Day() != 28 || next.Month() != time.February {
		t.Fatalf("período enero/febrero inesperado: %v → %v; next %v", start, end, next)
	}
	start, _, next = billing.SubscriptionPeriodWindow(sub, time.Date(2026, time.March, 10, 0, 0, 0, 0, loc))
	if start.Day() != 28 || start.Month() != time.February || next.Day() != 31 || next.Month() != time.March {
		t.Fatalf("no recuperó día 31 tras febrero: %v next %v", start, next)
	}
	leap := time.Date(2028, time.January, 31, 0, 0, 0, 0, loc)
	sub.ContractStartedOn = &leap
	_, end, next = billing.SubscriptionPeriodWindow(sub, time.Date(2028, time.February, 10, 0, 0, 0, 0, loc))
	if next.Day() != 29 || next.Month() != time.February || end.Day() != 28 {
		t.Fatalf("bisiesto 2028 debe usar 29/02: end=%v next=%v", end, next)
	}
	// Contratación 29/02/2028: febrero 2029 se ajusta a 28 y marzo recupera 29.
	leapStart := time.Date(2028, time.February, 29, 0, 0, 0, 0, loc)
	sub.ContractStartedOn = &leapStart
	start, _, next = billing.SubscriptionPeriodWindow(sub, time.Date(2029, time.March, 10, 0, 0, 0, 0, loc))
	if start.Month() != time.February || start.Day() != 28 || next.Month() != time.March || next.Day() != 29 {
		t.Fatalf("aniversario de bisiesto debe ajustar febrero y recuperar 29: start=%v next=%v", start, next)
	}
}

func TestBillingAnnualContractExampleAndComplement(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, _, sub := lifecycleFixture(t, client, "Anual SA", 15)
	start := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)
	if err := model.Update(ctx, &sub, db.Values{
		"billing_interval": models.BillingIntervalAnnual, "annual_prepaid_at": start,
		"contract_started_on": start, "contract_ends_on": time.Date(2027, time.January, 15, 12, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}
	sub, err := model.Query[models.Subscription]().Find(ctx, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sub.BillingInterval != models.BillingIntervalAnnual || sub.AnnualPrepaidAt == nil || sub.ContractStartedOn == nil {
		t.Fatalf("suscripción anual no persistida: %+v", sub)
	}
	approveRule(t, ctx, models.RuleTaxRatePercent, int64Ptr(10), nil, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))

	period, err := billing.OpenPeriod(ctx, &sub, time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if period.StartsOn.Day() != 15 || period.StartsOn.Month() != time.January || period.EndsOn.Day() != 14 || period.EndsOn.Month() != time.January {
		t.Fatalf("período anual debe ir del 15/01 al 14/01: %v → %v", period.StartsOn, period.EndsOn)
	}
	regular, err := billing.ClosePeriod(ctx, period.ID, time.Date(2027, time.January, 20, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if regular.NetAmount != 1620000 || regular.TaxAmount != 162000 || regular.TotalAmount != 1782000 || regular.DiscountAmount != 180000 {
		t.Fatalf("anual base incorrecto: neto=%d iva=%d total=%d desc=%d", regular.NetAmount, regular.TaxAmount, regular.TotalAmount, regular.DiscountAmount)
	}
	// Idempotencia del cierre regular.
	again, err := billing.ClosePeriod(ctx, period.ID, time.Date(2027, time.January, 20, 0, 0, 0, 0, time.UTC))
	if err != nil || again.ID != regular.ID {
		t.Fatalf("cierre anual debe ser idempotente: %v %v", again, err)
	}

	expKey := "annual-expand-5"
	_, comp, err := billing.ExpandCapacity(ctx, &sub, 5, nil, "5 plazas mes 3", &expKey, time.Date(2026, time.March, 15, 12, 0, 0, 0, time.UTC), "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if comp == nil || comp.RecordKind != models.BillingRecordKindAnnualComplement || comp.NetAmount != 450000 || comp.TaxAmount != 45000 || comp.TotalAmount != 495000 || comp.DiscountAmount != 50000 {
		t.Fatalf("complemento anual incorrecto: %+v", comp)
	}
	if comp.SourceRecordID == nil || *comp.SourceRecordID != regular.ID {
		t.Fatal("complemento debe vincularse al registro anual regular")
	}
	// Reintento idempotente de la ampliación no duplica complemento.
	_, comp2, err := billing.ExpandCapacity(ctx, &sub, 5, nil, "retry", &expKey, time.Date(2026, time.March, 15, 12, 0, 0, 0, time.UTC), "127.0.0.1")
	if err != nil || comp2 == nil || comp2.ID != comp.ID {
		t.Fatalf("ampliación idempotente falló: %v %v", comp2, err)
	}
	count, _ := model.Query[models.BillingRecord]().WhereEq("record_kind", models.BillingRecordKindAnnualComplement).Count(ctx)
	if count != 1 {
		t.Fatalf("no debe duplicar complemento anual: %d", count)
	}
	// Segunda ampliación sucesiva: mes 4 => 9 meses restantes.
	key2 := "annual-expand-2"
	_, comp3, err := billing.ExpandCapacity(ctx, &sub, 2, nil, "2 plazas mes 4", &key2, time.Date(2026, time.April, 15, 12, 0, 0, 0, time.UTC), "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	expectedNet := int64(2*10000*9) - int64(2*10000*9)*10/100
	if comp3.NetAmount != expectedNet || comp3.TotalAmount != expectedNet+expectedNet*10/100 {
		t.Fatalf("segundo complemento incorrecto: neto=%d total=%d esperado %d", comp3.NetAmount, comp3.TotalAmount, expectedNet)
	}
}

func TestBillingCancellationWithdrawalAndExpressRenewal(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, _, sub := lifecycleFixture(t, client, "Cancel SA", 5)
	actor := client.Create(factories.User)
	end := time.Date(2026, time.February, 15, 12, 0, 0, 0, time.UTC)
	if err := model.Update(ctx, &sub, db.Values{"contract_ends_on": end, "commercial_acceptance_at": *sub.ContractStartedOn}); err != nil {
		t.Fatal(err)
	}
	key := "cancel-1"
	at := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	if _, err := billing.RequestCancellation(ctx, &sub, &actor, "fin", &key, at, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	fresh, _ := model.Query[models.Subscription]().Find(ctx, sub.ID)
	if fresh.Status != models.SubscriptionActive || !fresh.IsEnabled(at) || fresh.CancellationEffectiveOn == nil || !fresh.CancellationEffectiveOn.Equal(end) {
		t.Fatalf("cancelación programada no debe deshabilitar acceso: %+v", fresh)
	}
	withdrawKey := "withdraw-1"
	if _, err := billing.WithdrawCancellation(ctx, &fresh, &actor, "", &withdrawKey, at, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	fresh, _ = model.Query[models.Subscription]().Find(ctx, sub.ID)
	if fresh.CancellationEffectiveOn != nil {
		t.Fatal("retiro debe limpiar cancelación programada")
	}
	if _, err := billing.RequestCancellation(ctx, &fresh, &actor, "", &key, at, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if err := billing.ApplyDueLifecycleEvents(ctx, end); err != nil {
		t.Fatal(err)
	}
	fresh, _ = model.Query[models.Subscription]().Find(ctx, sub.ID)
	if fresh.Status != models.SubscriptionCancelled {
		t.Fatalf("cancelación debe hacerse efectiva al fin del período: %q", fresh.Status)
	}
	// Renovación exclusivamente expresa.
	newEnd := billing.AddMonthsAnchored(end, 1)
	renewKey := "renew-1"
	if _, err := billing.RenewSubscription(ctx, &fresh, newEnd, &actor, "", &renewKey, end, ""); !errors.Is(err, billing.ErrInvalidTransition) {
		t.Fatalf("renovación sin aceptación nueva: %v", err)
	}
	platform := client.Create(factories.User.State(factories.Superadmin))
	if _, err := representation.Grant(ctx, representation.GrantInput{
		UserID: actor.ID, OrganizationID: &sub.OrganizationID, Scope: models.EventSubscriptionContract, GrantedAt: at,
	}, &platform, ""); err != nil {
		t.Fatal(err)
	}
	approvedBy := "fixture"
	contract := models.LegalDocumentVersion{
		DocumentID: "fixture-renewal", Slug: "contrato-suscripcion", Version: "1", Language: "es",
		PresentedText: "Renovación expresa ficticia", EffectiveFrom: at, ChangeClassification: models.ChangeMaterial,
		Approved: true, ApprovedBy: &approvedBy, ApprovedAt: &at,
	}
	contract.SHA256 = legalacceptance.SHA256Text(contract.PresentedText)
	if err := model.Create(ctx, &contract); err != nil {
		t.Fatal(err)
	}
	capacity := models.CapacityAuthorizedRepresentative
	event := models.LegalAcceptanceEvent{
		EventType: models.EventSubscriptionContract, DocumentVersionID: contract.ID, ActorUserID: &actor.ID,
		OrganizationID: &sub.OrganizationID, RepresentationCapacity: &capacity, OccurredAt: at,
		PresentedTextSHA256: contract.SHA256, AcceptanceMethod: models.MethodExplicitCheckbox,
		EvidenceRef: "fixture-renewal", IntegrityHash: contract.SHA256,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	if _, err := billing.RenewSubscription(ctx, &fresh, newEnd, &actor, "renovación expresa", &renewKey, end, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	fresh, _ = model.Query[models.Subscription]().Find(ctx, sub.ID)
	if fresh.Status != models.SubscriptionActive || fresh.ContractEndsOn == nil || !fresh.ContractEndsOn.Equal(newEnd) || fresh.RenewalMode != models.RenewalExpressRenewal {
		t.Fatalf("renovación expresa incorrecta: %+v", fresh)
	}
	// Sin nueva renovación expresa, finaliza al vencer.
	if err := billing.ApplyDueLifecycleEvents(ctx, newEnd); err != nil {
		t.Fatal(err)
	}
	fresh, _ = model.Query[models.Subscription]().Find(ctx, sub.ID)
	if fresh.Status != models.SubscriptionCancelled {
		t.Fatalf("sin renovación expresa debe finalizar: %q", fresh.Status)
	}
}

func TestBillingOverdueRulesPendingVsApproved(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, _, sub := lifecycleFixture(t, client, "Mora SA", 2)
	now := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)
	period := models.BillingPeriod{SubscriptionID: sub.ID, StartsOn: time.Date(2026, time.February, 15, 0, 0, 0, 0, time.UTC), EndsOn: time.Date(2026, time.March, 14, 0, 0, 0, 0, time.UTC), Status: models.BillingPeriodClosed}
	if err := model.Create(ctx, &period); err != nil {
		t.Fatal(err)
	}
	due := now.AddDate(0, 0, -40)
	record := models.BillingRecord{BillingPeriodID: period.ID, BillableMembers: 2, PricePerMember: 10000, Amount: 150000, NetAmount: 150000, TotalAmount: 150000, Currency: "PYG", RecordKind: models.BillingRecordKindRegular, FiscalDocumentStatus: models.FiscalNotApplicableInternal, Status: models.BillingRecordIssued, IsInternal: true, DueOn: &due}
	if err := model.Create(ctx, &record); err != nil {
		t.Fatal(err)
	}
	// Reglas de mora pendientes: no suspende ni genera eventos.
	if err := billing.EvaluateOverdue(ctx, now); err != nil {
		t.Fatal(err)
	}
	fresh, _ := model.Query[models.Subscription]().Find(ctx, sub.ID)
	if fresh.Status != models.SubscriptionActive {
		t.Fatalf("regla pendiente no debe suspender: %q", fresh.Status)
	}
	approveRule(t, ctx, models.RuleOverdueNoticeDays, int64Ptr(10), nil, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	approveRule(t, ctx, models.RuleOverdueSuspendDays, int64Ptr(30), nil, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	if err := billing.EvaluateOverdue(ctx, now); err != nil {
		t.Fatal(err)
	}
	fresh, _ = model.Query[models.Subscription]().Find(ctx, sub.ID)
	if fresh.Status != models.SubscriptionSuspended {
		t.Fatalf("mora aprobada >=30 días debe suspender: %q", fresh.Status)
	}
	count, _ := model.Query[models.SubscriptionLifecycleEvent]().WhereEq("subscription_id", sub.ID).Count(ctx)
	if count < 2 {
		t.Fatalf("deben registrarse eventos de mora y suspensión: %d", count)
	}
	adjCount, _ := model.Query[models.BillingAdjustment]().Count(ctx)
	if adjCount != 0 {
		t.Fatal("no deben aplicarse intereses ni cargos no aprobados")
	}
	admin := client.Create(factories.User.State(factories.Superadmin))
	client.TravelTo(now)
	if err := model.Update(ctx, &fresh, db.Values{
		"commercial_acceptance_at": due, "contract_ends_on": now.AddDate(0, 1, 0),
	}); err != nil {
		t.Fatal(err)
	}
	if err := billing.Reactivate(ctx, &fresh, &admin, ""); !errors.Is(err, billing.ErrInvalidTransition) {
		t.Fatalf("reactivación sin pago: %v", err)
	}
	payment, err := billing.RecordPayment(ctx, record.ID, billing.PaymentInput{
		Amount: record.TotalAmount, PaidOn: now, Method: models.PaymentTransfer,
	}, &admin, now, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := billing.Reactivate(ctx, &fresh, &admin, ""); !errors.Is(err, billing.ErrInvalidTransition) {
		t.Fatalf("reactivación con pago sin conciliar: %v", err)
	}
	if _, err := billing.ReconcilePayment(ctx, payment.ID, &admin, now, ""); err != nil {
		t.Fatal(err)
	}
	if err := billing.Reactivate(ctx, &fresh, &admin, ""); err != nil || fresh.Status != models.SubscriptionActive {
		t.Fatalf("reactivación después de conciliar: %v", err)
	}

}

func TestBillingPaymentsReconciliationReversalAndAdjustments(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	actor := client.Create(factories.User)
	// Fixture directo de organización/período/registro.
	o := models.Organization{Kind: models.OrganizationCompany, TradeName: "Pagos SA", LegalName: "Pagos SA", TaxID: "800-222222-2", ContactName: "A", Email: "pagos@example.test", Status: models.OrganizationActive, EnrollmentToken: "pagos"}
	if err := model.Create(ctx, &o); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)
	sub := models.Subscription{OrganizationID: o.ID, Status: models.SubscriptionActive, CutoffDay: 1, BillingAnchor: models.AnchorContractAnniv, ContractStartedOn: &start, ContractEndsOn: timePtr(start.AddDate(0, 1, 0)), BillingStartsOn: &start, RenewalMode: models.RenewalExpressOnly}
	if err := model.Create(ctx, &sub); err != nil {
		t.Fatal(err)
	}
	period := models.BillingPeriod{SubscriptionID: sub.ID, StartsOn: start, EndsOn: start.AddDate(0, 1, -1), Status: models.BillingPeriodClosed}
	if err := model.Create(ctx, &period); err != nil {
		t.Fatal(err)
	}
	record := models.BillingRecord{BillingPeriodID: period.ID, BillableMembers: 15, PricePerMember: 10000, Amount: 100000, NetAmount: 100000, TotalAmount: 100000, Currency: "PYG", RecordKind: models.BillingRecordKindRegular, FiscalDocumentStatus: models.FiscalNotApplicableInternal, Status: models.BillingRecordIssued, IsInternal: true}
	if err := model.Create(ctx, &record); err != nil {
		t.Fatal(err)
	}
	ref := "TRX-1"
	key := "pay-1"
	pay, err := billing.RecordPayment(ctx, record.ID, billing.PaymentInput{Amount: 60000, PaidOn: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), Method: models.PaymentTransfer, Reference: &ref, IdempotencyKey: &key}, &actor, start, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	replay, err := billing.RecordPayment(ctx, record.ID, billing.PaymentInput{Amount: 60000, PaidOn: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), Method: models.PaymentTransfer, Reference: &ref, IdempotencyKey: &key}, &actor, start, "127.0.0.1")
	if err != nil || replay.ID != pay.ID {
		t.Fatalf("pago idempotente falló: %v %v", replay, err)
	}
	ref2 := "TRX-1"
	otherKey := "pay-dup"
	if _, err := billing.RecordPayment(ctx, record.ID, billing.PaymentInput{Amount: 1000, PaidOn: time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC), Method: models.PaymentTransfer, Reference: &ref2, IdempotencyKey: &otherKey}, &actor, start, "127.0.0.1"); !errors.Is(err, billing.ErrDuplicatePayment) {
		t.Fatalf("referencia duplicada debe rechazarse: %v", err)
	}
	ref3 := "TRX-2"
	second, err := billing.RecordPayment(ctx, record.ID, billing.PaymentInput{Amount: 40000, PaidOn: time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC), Method: models.PaymentTransfer, Reference: &ref3}, &actor, start, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := billing.ReconcilePayment(ctx, pay.ID, &actor, start, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := billing.ReversePayment(ctx, second.ID, &actor, "duplicado", start, "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	loaded, err := model.Query[models.BillingRecord]().WhereEq("id", record.ID).With("payments").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.PaymentStatus() != models.BillingStatusPartial || loaded.PaidAmount() != 60000 {
		t.Fatalf("reversión debe excluir pago: pagado=%d estado=%s", loaded.PaidAmount(), loaded.PaymentStatus())
	}
	adjKey := "adj-1"
	adj, err := billing.CreateAdjustment(ctx, billing.AdjustmentInput{BillingRecordID: record.ID, Kind: models.AdjustmentCredit, NetAmount: 40000, TaxAmount: 0, TotalAmount: 40000, Reason: "diferencia conciliada", IdempotencyKey: &adjKey}, &actor, start, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	replayAdj, err := billing.CreateAdjustment(ctx, billing.AdjustmentInput{BillingRecordID: record.ID, Kind: models.AdjustmentCredit, NetAmount: 40000, TaxAmount: 0, TotalAmount: 40000, Reason: "diferencia conciliada", IdempotencyKey: &adjKey}, &actor, start, "127.0.0.1")
	if err != nil || replayAdj.ID != adj.ID {
		t.Fatalf("ajuste idempotente falló: %v %v", replayAdj, err)
	}
	// Registro emitido y ajuste son inmutables.
	if err := model.Update(ctx, &record, db.Values{"total_amount": 1}); err == nil {
		t.Fatal("registro emitido debe ser inmutable")
	}
	if _, err := db.Exec(ctx, "UPDATE billing_adjustments SET reason = 'x' WHERE id = ?", adj.ID); err == nil {
		t.Fatal("ajuste debe ser inmutable")
	}
}

func TestBillingExportAuthorizationIsolationAndSingleUseToken(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User.State(factories.Superadmin))
	otherAdmin := client.Create(factories.User.State(factories.Superadmin))
	makeOrgRecord := func(name string) (models.Organization, models.BillingRecord) {
		org := models.Organization{Kind: models.OrganizationCompany, TradeName: name, LegalName: name, TaxID: "800-" + str.Random(6), ContactName: "A", Email: str.Random(5) + "@example.test", Status: models.OrganizationActive, EnrollmentToken: str.Random(10)}
		if err := model.Create(ctx, &org); err != nil {
			t.Fatal(err)
		}
		start := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)
		sub := models.Subscription{OrganizationID: org.ID, Status: models.SubscriptionActive, CutoffDay: 1, BillingAnchor: models.AnchorContractAnniv, ContractStartedOn: &start, ContractEndsOn: timePtr(start.AddDate(0, 1, 0)), BillingStartsOn: &start, RenewalMode: models.RenewalExpressOnly}
		if err := model.Create(ctx, &sub); err != nil {
			t.Fatal(err)
		}
		period := models.BillingPeriod{SubscriptionID: sub.ID, StartsOn: start, EndsOn: start.AddDate(0, 1, -1), Status: models.BillingPeriodClosed}
		if err := model.Create(ctx, &period); err != nil {
			t.Fatal(err)
		}
		rec := models.BillingRecord{BillingPeriodID: period.ID, BillableMembers: 15, PricePerMember: 10000, Amount: 150000, NetAmount: 150000, TotalAmount: 150000, Currency: "PYG", RecordKind: models.BillingRecordKindRegular, FiscalDocumentStatus: models.FiscalNotApplicableInternal, Status: models.BillingRecordIssued, IsInternal: true}
		if err := model.Create(ctx, &rec); err != nil {
			t.Fatal(err)
		}
		return org, rec
	}
	orgA, recA := makeOrgRecord("Export A")
	_, recB := makeOrgRecord("Export B")
	export, token, err := billing.GenerateBillingExport(ctx, admin.ID, billing.BillingExportFilter{OrganizationID: orgA.ID}, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if export.RowCount != 1 || len(token) != 48 || export.DownloadTokenHash == token || len(export.DownloadTokenHash) != 64 {
		t.Fatalf("exportación/token inesperado: %+v token=%q", export, token)
	}
	payload, sha, err := billing.DownloadBillingExport(ctx, export.ID, admin.ID, token)
	if err != nil || sha != export.SHA256 {
		t.Fatalf("descarga falló: %v", err)
	}
	body := string(payload)
	if !strings.Contains(body, `"organization_id":`+fmt.Sprint(orgA.ID)) || strings.Contains(body, fmt.Sprintf(`"id":%d`, recB.ID)) || !strings.Contains(body, `"is_internal":true`) || !strings.Contains(body, `"fiscal_document_status":"not_applicable_internal"`) {
		t.Fatalf("exportación con aislamiento/etiqueta incorrecta: %s", body)
	}
	if _, _, err := billing.DownloadBillingExport(ctx, export.ID, admin.ID, token); !errors.Is(err, billing.ErrBillingExportUnauthorized) {
		t.Fatalf("token debe ser de un solo uso: %v", err)
	}
	export2, token2, err := billing.GenerateBillingExport(ctx, admin.ID, billing.BillingExportFilter{OrganizationID: orgA.ID}, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := billing.DownloadBillingExport(ctx, export2.ID, otherAdmin.ID, token2); !errors.Is(err, billing.ErrBillingExportUnauthorized) {
		t.Fatalf("otro administrador no debe descargar: %v", err)
	}
	if recA.ID == recB.ID {
		t.Fatal("fixture inválido")
	}
}

func TestBillingRuleValidationAndTypedDefaults(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := time.Now().UTC()
	pending := int64(150)
	if err := billing.ValidateRuleSetting(&models.BillingRuleSetting{RuleKey: models.RuleTaxRatePercent, Status: models.BillingRuleApproved, IntegerValue: &pending, EffectiveFrom: now}); err == nil {
		t.Fatal("regla inválida o aprobada sin aprobador debe rechazarse")
	}
	badText := "invented"
	if err := billing.ValidateRuleSetting(&models.BillingRuleSetting{RuleKey: models.RuleAdditionalChargeMode, Status: models.BillingRuleApproved, TextValue: &badText, EffectiveFrom: now}); err == nil {
		t.Fatal("modo de cobro desconocido debe rechazarse")
	}
	if _, ok, err := billing.EffectiveInt(ctx, models.RuleTaxRatePercent, now); err != nil || ok {
		t.Fatalf("IVA pending debe estar inerte: ok=%v err=%v", ok, err)
	}
	approveRule(t, ctx, models.RuleTaxRatePercent, int64Ptr(10), nil, now.Add(-time.Hour))
	if rate, ok, err := billing.EffectiveInt(ctx, models.RuleTaxRatePercent, now); err != nil || !ok || rate != 10 {
		t.Fatalf("IVA aprobado debe aplicarse: %d ok=%v err=%v", rate, ok, err)
	}
}

func TestBillingConcurrentExpandIdempotent(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, _, sub := lifecycleFixture(t, client, "Concurrente SA", 15)
	now := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	key := "same-expansion"
	var wg sync.WaitGroup
	ids := make(chan int64, 2)
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			change, _, err := billing.ExpandCapacity(db.Concurrent(ctx), &sub, 2, nil, "concurrente", &key, now, "127.0.0.1")
			if err != nil {
				errs <- err
				return
			}
			ids <- change.ID
		}()
	}
	wg.Wait()
	close(ids)
	close(errs)
	for err := range errs {
		t.Fatalf("ampliación concurrente falló: %v", err)
	}
	seen := map[int64]bool{}
	for id := range ids {
		seen[id] = true
	}
	if len(seen) != 1 {
		t.Fatalf("misma clave concurrente devolvió cambios distintos: %v", seen)
	}
	loaded, _ := model.Query[models.Subscription]().Find(ctx, sub.ID)
	if loaded.AdditionalCapacity != 2 {
		t.Fatalf("capacidad aplicada una sola vez: %d", loaded.AdditionalCapacity)
	}
}
