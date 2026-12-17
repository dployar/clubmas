package commands

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/schedule"

	"app/services/billing"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()

	s.Call("avatars.retry-cleanups", RetryPendingCleanups).EveryFiveMinutes()

	// 03:05 UTC equivale a las 00:05 de America/Asuncion (UTC-3).
	s.Call("billing.close-periods", func(ctx context.Context) error {
		return billing.CloseDuePeriods(ctx, date.Now(ctx))
	}).DailyAt("03:05")

	s.Call("billing.trial-reminders", func(ctx context.Context) error {
		return billing.SendTrialReminders(ctx, date.Now(ctx))
	}).DailyAt("12:00")

	// 03:15 UTC equivale a las 00:15 de America/Asuncion (UTC-3).
	s.Call("billing.expire-trials", func(ctx context.Context) error {
		return billing.ExpireTrials(ctx, date.Now(ctx))
	}).DailyAt("03:15")
}
