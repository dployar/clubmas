package billing

import (
	"time"

	"app/models"
)

var asuncionLocation = func() *time.Location {
	loc, err := time.LoadLocation("America/Asuncion")
	if err != nil {
		return time.UTC
	}
	return loc
}()

func daysInMonth(year int, month time.Month, loc *time.Location) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, loc).Day()
}

// AddMonthsAnchored suma meses conservando el día de aniversario original y
// ajustando al último día disponible en meses más cortos (29/30/31, febrero,
// bisiestos). El llamador siempre parte de la fecha ancla original para que el
// día se recupere en el mes siguiente.
func AddMonthsAnchored(anchor time.Time, months int) time.Time {
	loc := anchor.Location()
	if loc == nil {
		loc = asuncionLocation
	}
	total := anchor.Year()*12 + int(anchor.Month()-1) + months
	year := total / 12
	month := time.Month(total%12 + 1)
	day := anchor.Day()
	if maxDay := daysInMonth(year, month, loc); day > maxDay {
		day = maxDay
	}
	return time.Date(year, month, day, anchor.Hour(), anchor.Minute(), anchor.Second(), anchor.Nanosecond(), loc)
}

// SubscriptionPeriodWindow devuelve [inicio, fin inclusivo] y el inicio del
// período siguiente para la suscripción en el instante dado.
func SubscriptionPeriodWindow(subscription *models.Subscription, at time.Time) (time.Time, time.Time, time.Time) {
	loc := asuncionLocation
	local := at.In(loc)
	months := 1
	if subscription.BillingInterval == models.BillingIntervalAnnual {
		months = 12
	}
	if subscription.BillingAnchor == models.AnchorContractAnniv && subscription.ContractStartedOn != nil {
		anchorDate := subscription.ContractStartedOn.In(loc)
		anchor := time.Date(anchorDate.Year(), anchorDate.Month(), anchorDate.Day(), 0, 0, 0, 0, loc)
		start := anchor
		next := AddMonthsAnchored(anchor, months)
		index := 0
		for i := 0; i < 240 && !local.Before(next); i++ {
			index++
			start = next
			next = AddMonthsAnchored(anchor, (index+1)*months)
		}
		if local.Before(start) {
			index = 0
			start = anchor
			next = AddMonthsAnchored(anchor, months)
		}
		return start.In(loc), next.AddDate(0, 0, -1).In(loc), next.In(loc)
	}
	start, end := periodWindow(subscription.CutoffDay, at)
	if months == 12 {
		next := AddMonthsAnchored(start, 12)
		return start, next.AddDate(0, 0, -1), next
	}
	next := AddMonthsAnchored(start, 1)
	return start, end, next
}

// CurrentPeriodStart devuelve el inicio del período que contiene at.
func CurrentPeriodStart(subscription *models.Subscription, at time.Time) time.Time {
	start, _, _ := SubscriptionPeriodWindow(subscription, at)
	return start
}
