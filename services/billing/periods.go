package billing

import (
	"context"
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
	start, end := periodWindow(subscription.CutoffDay, at)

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

// ClosePeriod cuenta membresías activas, copia la tarifa vigente y genera el
// registro interno de facturación de un período.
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
		if period.Status == models.BillingPeriodClosed {
			return nil
		}

		subscription, err := model.Query[models.Subscription]().Find(ctx, period.SubscriptionID)
		if err != nil {
			return err
		}

		billable, err := model.Query[models.OrganizationMembership]().
			WhereEq("organization_id", subscription.OrganizationID).
			WhereEq("status", models.MembershipActive).
			Count(ctx)
		if err != nil {
			return err
		}

		kind := ""
		program, err := model.Query[models.BenefitProgram]().
			WhereEq("organization_id", subscription.OrganizationID).
			OrderBy("id").
			First(ctx)
		if err == nil {
			kind = program.Kind
		} else if !db.IsNotFound(err) {
			return err
		}

		price, err := PricePerMember(ctx, subscription.OrganizationID, kind, period.EndsOn)
		if err != nil {
			return err
		}

		created := models.BillingRecord{
			BillingPeriodID: period.ID,
			BillableMembers: billable,
			PricePerMember:  price,
			Amount:          int64(billable) * price,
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
