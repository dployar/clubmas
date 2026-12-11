package commands

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/schedule"

	"app/services/billing"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()

	// 03:05 UTC equivale a las 00:05 de America/Asuncion (UTC-3).
	s.Call("billing.close-periods", func(ctx context.Context) error {
		return billing.CloseDuePeriods(ctx, date.Now(ctx))
	}).DailyAt("03:05")

	s.Call("billing.trial-reminders", func(ctx context.Context) error {
		return billing.SendTrialReminders(ctx, date.Now(ctx))
	}).DailyAt("12:00")
}
