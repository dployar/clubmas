package billing

import (
	"context"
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
	start, end := periodWindowFor(subscription.BillingInterval, subscription.CutoffDay, at)

	period, err := model.Query[models.BillingPeriod]().
		WhereEq("subscription_id", subscription.ID).
		WhereEq("starts_on", start).
		First(ctx)
	if db.IsNotFound(err) {
		created := models.BillingPeriod{
			SubscriptionID: subscription.ID,
			StartsOn:       start,
			EndsOn:         end,
			Status:         models.BillingPeriodOpen,
		}
		if err := model.Create(ctx, &created); err != nil {
			return nil, err
		}
		return &created, nil
	}
	if err != nil {
		return nil, err
	}

	return &period, nil
}

// ClosePeriod cierra un período pago: reconstruye las membresías activas al
// corte, agrupa por programa, aplica la tarifa correspondiente y guarda el
// registro interno. Si no puede reconstruir el importe, deja el período y el
// registro pendientes de revisión.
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

		existing, err := model.Query[models.BillingRecord]().WhereEq("billing_period_id", period.ID).First(ctx)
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

		subscription, err := model.Query[models.Subscription]().Find(ctx, period.SubscriptionID)
		if err != nil {
			return err
		}

		// Los períodos anteriores al primer período pago no se cobran.
		if subscription.BillingStartsOn != nil && period.StartsOn.Before(*subscription.BillingStartsOn) {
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

		amount := Calculate(terms, lines, annualPaid(&subscription, at))
		items := amount.BillingLineItems()
		snapshot := terms.Snapshot()

		created := models.BillingRecord{
			BillingPeriodID: period.ID,
			BillableMembers: amount.Members,
			PricePerMember:  terms.PricePerMember,
			Amount:          amount.Total,
			LineItems:       &items,
			TermsSnapshot:   &snapshot,
			Status:          models.BillingRecordIssued,
			IsInternal:      true,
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

		record = &created

		return nil
	})
	if err != nil {
		return nil, err
	}

	return record, nil
}

// billablePrograms reconstruye las membresías activas al corte y las agrupa por
// programa, resolviendo la tarifa particular de cada tipo de programa. Devuelve
// una nota cuando no puede reconstruir el importe.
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
		default:
			// Si el estado cambió después del corte, el padrón al corte es ambiguo.
			for _, changed := range []*time.Time{membership.SuspendedAt, membership.DeactivatedAt} {
				if changed != nil && changed.After(cutoff) {
					return nil, "Una membresía cambió de estado después del corte y no se puede reconstruir el padrón.", nil
				}
			}
		}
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
		BillingPeriodID: period.ID,
		Status:          models.BillingRecordPendingReview,
		ReviewNote:      &note,
		IsInternal:      true,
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

// CloseDuePeriods cierra los períodos terminados y abre el período actual.
func CloseDuePeriods(ctx context.Context, at time.Time) error {
	subscriptions, err := model.Query[models.Subscription]().Get(ctx)
	if err != nil {
		return err
	}

	for i := range subscriptions {
		subscription := &subscriptions[i]
		if !subscription.IsEnabled(at) {
			continue
		}

		period, err := OpenPeriod(ctx, subscription, at)
		if err != nil {
			return err
		}

		endOfPeriod := endOfDay(period.EndsOn)
		if period.Status == models.BillingPeriodOpen && at.After(endOfPeriod) {
			if _, err := ClosePeriod(ctx, period.ID, at); err != nil {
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

// periodWindowFor calcula el rango del período según el intervalo de facturación.
func periodWindowFor(interval string, cutoffDay int, at time.Time) (time.Time, time.Time) {
	start, monthlyEnd := periodWindow(cutoffDay, at)
	if interval != models.BillingIntervalAnnual {
		return start, monthlyEnd
	}

	return start, start.AddDate(1, 0, 0).AddDate(0, 0, -1)
}

func periodWindow(cutoffDay int, at time.Time) (time.Time, time.Time) {
	if cutoffDay < 1 || cutoffDay > 28 {
		cutoffDay = 1
	}

	location, err := time.LoadLocation("America/Asuncion")
	if err != nil {
		location = time.UTC
	}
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
