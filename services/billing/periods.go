package billing

import (
	"context"
	"fmt"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

// OpenPeriod devuelve el período vigente de la suscripción, creándolo si falta.
func OpenPeriod(ctx context.Context, subscription *models.Subscription, at time.Time) (*models.BillingPeriod, error) {
	start, end, _ := SubscriptionPeriodWindow(subscription, at)
	kind := models.BillingPeriodOpen
	periodKind := "monthly"
	if subscription.BillingInterval == models.BillingIntervalAnnual {
		periodKind = "annual"
	}

	period, err := model.Query[models.BillingPeriod]().
		WhereEq("subscription_id", subscription.ID).
		WhereEq("starts_on", start).
		First(ctx)
	if db.IsNotFound(err) {
		count, countErr := model.Query[models.BillingPeriod]().WhereEq("subscription_id", subscription.ID).Count(ctx)
		if countErr != nil {
			return nil, countErr
		}
		snapshot := RulesSnapshot(ctx, at)
		created := models.BillingPeriod{
			SubscriptionID: subscription.ID,
			StartsOn:       start,
			EndsOn:         end,
			Status:         kind,
			PeriodKind:     periodKind,
			PeriodNumber:   count + 1,
			RuleSnapshot:   &snapshot,
		}
		if err := model.Create(ctx, &created); err != nil {
			if db.IsUniqueViolation(err) {
				existing, findErr := model.Query[models.BillingPeriod]().
					WhereEq("subscription_id", subscription.ID).
					WhereEq("starts_on", start).
					First(ctx)
				if findErr == nil {
					return &existing, nil
				}
			}
			return nil, err
		}
		return &created, nil
	}
	if err != nil {
		return nil, err
	}

	return &period, nil
}

// ClosePeriod cierra un período pago: reconstruye capacidad y colaboradores al
// corte, aplica la tarifa correspondiente y guarda el registro interno.
func ClosePeriod(ctx context.Context, periodID int64, at time.Time) (*models.BillingRecord, error) {
	var record *models.BillingRecord

	err := db.Transaction(ctx, func(ctx context.Context) error {
		period, err := model.Query[models.BillingPeriod]().
			WhereEq("id", periodID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}

		existing, err := model.Query[models.BillingRecord]().
			WhereEq("billing_period_id", period.ID).
			WhereEq("record_kind", models.BillingRecordKindRegular).
			First(ctx)
		if err == nil {
			record = &existing
			return nil
		}
		if !db.IsNotFound(err) {
			return err
		}
		if period.Status != models.BillingPeriodOpen {
			return nil
		}

		subscription, err := model.Query[models.Subscription]().WhereEq("id", period.SubscriptionID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		// Los períodos anteriores al primer período pago no se cobran.
		if subscription.BillingStartsOn != nil && civilBillingDate(period.StartsOn).Before(civilBillingDate(subscription.BillingStartsOn.In(asuncionLocation))) {
			return nil
		}

		if subscription.ContractEndsOn != nil &&
			!civilBillingDate(period.StartsOn).Before(civilBillingDate(subscription.ContractEndsOn.In(asuncionLocation))) {
			return nil
		}

		// Una aceptación previa sin primero período pago no se puede reconstruir.
		if subscription.BillingStartsOn == nil && subscription.CommercialAcceptanceAt != nil {
			created, err := openPendingReview(ctx, period, "La aceptación no registra el inicio del primer período pago.")
			if err != nil {
				return err
			}
			record = created
			return nil
		}

		lines, note, err := billablePrograms(ctx, &period, &subscription)
		if err != nil {
			return err
		}
		if note != "" {
			created, err := openPendingReview(ctx, period, note)
			if err != nil {
				return err
			}
			record = created
			return nil
		}

		terms, err := ResolveForSubscription(ctx, &subscription, "", period.EndsOn)
		if err != nil {
			return err
		}
		taxRate, err := TaxRatePercent(ctx, period.EndsOn)
		if err != nil {
			return err
		}
		months := AnnualMonths(&subscription)
		amount := CalculatePeriod(terms, lines, annualPaid(&subscription, at), months, taxRate)
		if subscription.BillingInterval != models.BillingIntervalAnnual {
			matches, err := monthlyQuotesMatch(ctx, period, amount, terms, taxRate)
			if err != nil {
				return err
			}
			if !matches {
				record, err = openPendingReview(ctx, period, "El cierre difiere de la ampliación autorizada; requiere revisión comercial.")
				return err
			}
		}
		items := amount.BillingLineItems()
		termsSnapshot := terms.Snapshot()
		rulesSnapshot := RulesSnapshot(ctx, at)

		activeMembers, err := ActiveMembersCount(ctx, subscription.OrganizationID, endOfDay(period.EndsOn))
		if err != nil {
			return err
		}
		created := models.BillingRecord{
			BillingPeriodID:      period.ID,
			BillableMembers:      activeMembers,
			PricePerMember:       terms.PricePerMember,
			Amount:               amount.Payable,
			NetAmount:            amount.Net,
			TaxAmount:            amount.Tax,
			TotalAmount:          amount.Payable,
			Currency:             models.PlanCurrencyPYG,
			DiscountAmount:       amount.Discount,
			LineItems:            &items,
			TermsSnapshot:        &termsSnapshot,
			RuleSnapshot:         &rulesSnapshot,
			RecordKind:           models.BillingRecordKindRegular,
			FiscalDocumentStatus: models.FiscalNotApplicableInternal,
			Status:               models.BillingRecordIssued,
			IsInternal:           true,
		}
		if err := model.Create(ctx, &created); err != nil {
			return err
		}

		if err := model.Update(ctx, &period, db.Values{
			"status":    models.BillingPeriodClosed,
			"closed_at": date.Now(ctx),
		}); err != nil {
			return err
		}

		key := fmt.Sprintf("period-closed:%d", period.ID)
		_ = recordLifecycleEvent(ctx, &subscription, models.LifecyclePeriodClosed, nil, "", at, &period.EndsOn, &key, map[string]any{"period_id": period.ID, "record_id": created.ID})
		record = &created

		return nil
	})
	if err != nil {
		return nil, err
	}

	return record, nil
}

// billablePrograms reconstruye las membresías activas al corte, agrega la
// capacidad contratada no ocupada (se factura capacidad, no solo uso) y agrupa
// por programa. Devuelve nota si no puede reconstruir el padrón.
func billablePrograms(ctx context.Context, period *models.BillingPeriod, subscription *models.Subscription) ([]ProgramCount, string, error) {
	memberships, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", subscription.OrganizationID).
		Get(ctx)
	if err != nil {
		return nil, "", err
	}

	cutoff := endOfDay(period.EndsOn)

	type programKey struct {
		id   int64
		kind string
	}

	counts := map[programKey]int{}
	activeTotal := 0
	for i := range memberships {
		membership := &memberships[i]

		switch membership.Status {
		case models.MembershipActive:
			if membership.ActivatedAt != nil && membership.ActivatedAt.After(cutoff) {
				continue
			}

			program, err := model.Query[models.BenefitProgram]().Find(ctx, membership.BenefitProgramID)
			if err != nil {
				if db.IsNotFound(err) {
					return nil, "Falta el programa de una membresía al corte.", nil
				}
				return nil, "", err
			}

			counts[programKey{id: program.ID, kind: program.Kind}]++
			activeTotal++
		default:
			// Si el estado cambió después del corte, el padrón al corte es ambiguo.
			for _, changed := range []*time.Time{membership.SuspendedAt, membership.DeactivatedAt} {
				if changed != nil && changed.After(cutoff) {
					return nil, "Una membresía cambió de estado después del corte y no se puede reconstruir el padrón.", nil
				}
			}
		}
	}

	termsOrg, err := ResolveForSubscription(ctx, subscription, "", period.EndsOn)
	if err != nil {
		return nil, "", err
	}
	totalCapacity := termsOrg.IncludedMembers + subscription.AdditionalCapacity
	if gap := totalCapacity - activeTotal; gap > 0 {
		counts[programKey{id: 0, kind: "capacity"}] += gap
	}

	programs := make([]ProgramCount, 0, len(counts))
	for key, members := range counts {
		terms, err := ResolveForSubscription(ctx, subscription, key.kind, period.EndsOn)
		if err != nil {
			return nil, "", err
		}

		programs = append(programs, ProgramCount{
			ProgramID:      key.id,
			Kind:           key.kind,
			Members:        members,
			PricePerMember: terms.PricePerMember,
		})
	}

	sort.Slice(programs, func(i, j int) bool {
		if programs[i].Kind != programs[j].Kind {
			return programs[i].Kind < programs[j].Kind
		}
		return programs[i].ProgramID < programs[j].ProgramID
	})

	return programs, "", nil
}

// openPendingReview deja el período y su registro pendientes de revisión manual.
func openPendingReview(ctx context.Context, period models.BillingPeriod, note string) (*models.BillingRecord, error) {
	created := models.BillingRecord{
		BillingPeriodID:      period.ID,
		Status:               models.BillingRecordPendingReview,
		ReviewNote:           &note,
		IsInternal:           true,
		Currency:             models.PlanCurrencyPYG,
		RecordKind:           models.BillingRecordKindRegular,
		FiscalDocumentStatus: models.FiscalNotApplicableInternal,
	}
	if err := model.Create(ctx, &created); err != nil {
		return nil, err
	}

	if err := model.Update(ctx, &period, db.Values{"status": models.BillingPeriodPendingReview}); err != nil {
		return nil, err
	}

	return &created, nil
}

// annualPaid indica si el descuento anual corresponde: la suscripción es anual
// y el pago anticipado completo ya está registrado.
func annualPaid(subscription *models.Subscription, at time.Time) bool {
	if subscription.BillingInterval != models.BillingIntervalAnnual {
		return false
	}
	if subscription.AnnualPrepaidAt == nil {
		return false
	}

	return !subscription.AnnualPrepaidAt.After(at)
}

// CloseDuePeriods aplica cambios programados, cierra períodos terminados y abre
// el período actual.
func CloseDuePeriods(ctx context.Context, at time.Time) error {
	subscriptions, err := model.Query[models.Subscription]().Get(ctx)
	if err != nil {
		return err
	}

	today := civilBillingDate(at.In(asuncionLocation))
	for i := range subscriptions {
		subscription := &subscriptions[i]
		if subscription.CommercialAcceptanceAt == nil || subscription.BillingStartsOn == nil {
			continue
		}
		firstPaidDate := civilBillingDate(subscription.BillingStartsOn.In(asuncionLocation))
		due, err := model.Query[models.BillingPeriod]().
			WhereEq("subscription_id", subscription.ID).WhereEq("status", models.BillingPeriodOpen).
			WhereGe("starts_on", firstPaidDate).WhereLt("ends_on", today).
			OrderBy("starts_on").Get(ctx)
		if err != nil {
			return err
		}
		for _, period := range due {
			if _, err := ClosePeriod(ctx, period.ID, at); err != nil {
				return err
			}
		}
		if err := ApplyScheduledCapacityChanges(ctx, subscription, at); err != nil {
			return err
		}
		contractInForce := subscription.ContractEndsOn == nil || at.Before(*subscription.ContractEndsOn)
		if contractInForce && !at.Before(*subscription.BillingStartsOn) && subscription.IsEnabled(at) {
			if _, err := OpenPeriod(ctx, subscription, at); err != nil {
				return err
			}
		}
	}

	return nil
}

// SendTrialReminders avisa el vencimiento próximo de la prueba gratuita.
func SendTrialReminders(ctx context.Context, at time.Time) error {
	subscriptions, err := model.Query[models.Subscription]().
		WhereEq("status", models.SubscriptionTrialing).
		Get(ctx)
	if err != nil {
		return err
	}

	for i := range subscriptions {
		subscription := &subscriptions[i]
		if subscription.TrialEndsAt == nil || subscription.CommercialAcceptanceAt != nil {
			continue
		}
		remaining := subscription.TrialEndsAt.Sub(at)
		if remaining < 0 || remaining > 72*time.Hour {
			continue
		}

		organization, err := model.Query[models.Organization]().Find(ctx, subscription.OrganizationID)
		if err != nil {
			return err
		}

		if err := mail.To(mail.Address{Name: organization.TradeName, Email: organization.Email}).Queue(ctx, mails.TrialExpiring{
			Name:             organization.ContactName,
			OrganizationName: organization.TradeName,
			URL:              "/organization/subscription",
			EndsAt:           *subscription.TrialEndsAt,
		}); err != nil {
			return err
		}
	}

	return nil
}

func periodWindow(cutoffDay int, at time.Time) (time.Time, time.Time) {
	if cutoffDay < 1 || cutoffDay > 28 {
		cutoffDay = 1
	}

	location := asuncionLocation
	local := at.In(location)

	start := time.Date(local.Year(), local.Month(), cutoffDay, 0, 0, 0, 0, location)
	if local.Before(start) {
		start = start.AddDate(0, -1, 0)
	}
	end := start.AddDate(0, 1, 0).AddDate(0, 0, -1)

	return start, end
}

func endOfDay(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 59, 0, day.Location())
}
