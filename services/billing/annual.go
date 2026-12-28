package billing

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrInvalidAnnualContract = errors.New("operación inválida para contrato anual")
	ErrRulePending           = errors.New("la regla comercial requerida está pendiente de aprobación")
)

const AnnualContractMonths = 12

// AnnualMonths devuelve los meses contractuales del período: 12 para anual.
func AnnualMonths(subscription *models.Subscription) int {
	if subscription.BillingInterval == models.BillingIntervalAnnual {
		return AnnualContractMonths
	}
	return 1
}

// remainingContractMonths incluye el mes de activación y descuenta meses ya
// transcurridos del contrato anual.
func remainingContractMonths(subscription *models.Subscription, period *models.BillingPeriod, at time.Time) int {
	loc := asuncionLocation
	start := at
	if subscription.ContractStartedOn != nil {
		start = subscription.ContractStartedOn.In(loc)
	} else if period != nil {
		start = period.StartsOn.In(loc)
	}
	localAt := at.In(loc)
	elapsed := (localAt.Year()-start.Year())*12 + int(localAt.Month()-start.Month())
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed >= AnnualContractMonths {
		elapsed = AnnualContractMonths - 1
	}
	remaining := AnnualContractMonths - elapsed
	if remaining < 1 {
		remaining = 1
	}
	if remaining > AnnualContractMonths {
		remaining = AnnualContractMonths
	}
	return remaining
}

// CreateAnnualComplementRecord emite el comprobante interno complementario por
// nuevas plazas en un contrato anual, por los meses restantes incluyendo el mes
// de activación. No duplica el mínimo del contrato.
func CreateAnnualComplementRecord(ctx context.Context, subscription *models.Subscription, delta int, at time.Time, idempotencyKey string) (*models.BillingRecord, error) {
	if subscription.BillingInterval != models.BillingIntervalAnnual || delta <= 0 {
		return nil, ErrInvalidAnnualContract
	}
	mode, ok, err := EffectiveText(ctx, models.RuleAnnualAdditionalChargeMode, at)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrRulePending
	}
	if mode != models.AnnualComplementRemaining {
		return nil, errors.New("modo de complemento anual pendiente o no soportado")
	}
	if existing, err := model.Query[models.BillingRecord]().WhereEq("idempotency_key", idempotencyKey).First(ctx); err == nil {
		return &existing, nil
	} else if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	period, err := OpenPeriod(ctx, subscription, at)
	if err != nil {
		return nil, err
	}
	terms, err := ResolveForSubscription(ctx, subscription, "", at)
	if err != nil {
		return nil, err
	}
	remaining := remainingContractMonths(subscription, period, at)
	base := int64(delta) * terms.PricePerMember * int64(remaining)
	discount := int64(0)
	if annualPaid(subscription, at) {
		discount = base * int64(terms.AnnualDiscountPercent) / 100
	}
	net := base - discount
	taxRate, err := TaxRatePercent(ctx, at)
	if err != nil {
		return nil, err
	}
	tax := net * taxRate / 100
	total := net + tax
	items := models.BillingLineItems{{
		Kind:            "annual_complement",
		BillableMembers: delta,
		PricePerMember:  terms.PricePerMember,
		Subtotal:        base,
	}}
	termsSnapshot := terms.Snapshot()
	rulesSnapshot := RulesSnapshot(ctx, at)
	key := idempotencyKey
	record := models.BillingRecord{
		BillingPeriodID:      period.ID,
		BillableMembers:      delta,
		PricePerMember:       terms.PricePerMember,
		Amount:               total,
		NetAmount:            net,
		TaxAmount:            tax,
		TotalAmount:          total,
		Currency:             models.PlanCurrencyPYG,
		DiscountAmount:       discount,
		LineItems:            &items,
		TermsSnapshot:        &termsSnapshot,
		RuleSnapshot:         &rulesSnapshot,
		RecordKind:           models.BillingRecordKindAnnualComplement,
		FiscalDocumentStatus: models.FiscalNotApplicableInternal,
		IdempotencyKey:       &key,
		Status:               models.BillingRecordIssued,
		IsInternal:           true,
	}
	if source, err := model.Query[models.BillingRecord]().
		WhereEq("billing_period_id", period.ID).
		WhereEq("record_kind", models.BillingRecordKindRegular).
		First(ctx); err == nil {
		record.SourceRecordID = &source.ID
	} else if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err := model.Create(ctx, &record); err != nil {
		if db.IsUniqueViolation(err) {
			if existing, findErr := model.Query[models.BillingRecord]().WhereEq("idempotency_key", idempotencyKey).First(ctx); findErr == nil {
				return &existing, nil
			}
		}
		return nil, err
	}
	return &record, nil
}

// PreviewAnnualComplement calcula el ejemplo sin persistir.
func PreviewAnnualComplement(terms Terms, delta, remainingMonths int, annualPaid bool, taxRate int64) (base, discount, net, tax, total int64) {
	base = int64(delta) * terms.PricePerMember * int64(remainingMonths)
	if annualPaid {
		discount = base * int64(terms.AnnualDiscountPercent) / 100
	}
	net = base - discount
	tax = net * taxRate / 100
	total = net + tax
	return
}
