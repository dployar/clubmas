package coupons

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

var (
	// ErrMembershipInactive indica que el beneficiario no tiene una membresía activa.
	ErrMembershipInactive = errors.New("tu membresía no está activa")
	// ErrSubscriptionInactive indica que la institución no tiene la suscripción habilitada.
	ErrSubscriptionInactive = errors.New("la institución no tiene la suscripción habilitada")
	// ErrBenefitUnavailable indica que el beneficio no está publicado o vigente.
	ErrBenefitUnavailable = errors.New("el beneficio no está disponible")
	// ErrOutOfSchedule indica que hoy no corresponde o está fuera del horario.
	ErrOutOfSchedule = errors.New("el beneficio está fuera de los días y horarios habilitados")
	// ErrNoStock indica que no quedan cupos del beneficio.
	ErrNoStock = errors.New("no quedan cupos disponibles para este beneficio")
	// ErrMemberLimit indica que se alcanzó el límite por beneficiario.
	ErrMemberLimit = errors.New("alcanzaste el límite de cupones para este beneficio")
	// ErrDailyLimit indica que se alcanzó el límite diario.
	ErrDailyLimit = errors.New("alcanzaste el límite diario de cupones para este beneficio")
)

const defaultCouponHours = 48

// Issue genera un cupón para el beneficio si se cumplen todas las reglas del
// contrato. La membresía y el beneficio se bloquean para serializar los límites.
func Issue(ctx context.Context, benefit *models.Benefit, user *models.User) (*models.Coupon, error) {
	var issued *models.Coupon

	err := db.Transaction(ctx, func(ctx context.Context) error {
		membership, err := model.Query[models.OrganizationMembership]().
			WhereEq("email", user.Email).
			WhereEq("status", models.MembershipActive).
			OrderBy("id").
			LockForUpdate().
			First(ctx)
		if db.IsNotFound(err) {
			return ErrMembershipInactive
		}
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		enabled, err := subscriptionEnabled(ctx, membership.OrganizationID, now)
		if err != nil {
			return err
		}
		if !enabled {
			return ErrSubscriptionInactive
		}

		locked, err := model.Query[models.Benefit]().WhereEq("id", benefit.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if locked.Status != models.BenefitPublished || locked.EndsAt.Before(now) || locked.StartsAt.After(now) {
			return ErrBenefitUnavailable
		}

		merchant, err := model.Query[models.Merchant]().Find(ctx, locked.MerchantID)
		if err != nil {
			return err
		}
		if !merchant.IsActive() {
			return ErrBenefitUnavailable
		}
		if !withinSchedule(locked.WeeklySchedule, now) {
			return ErrOutOfSchedule
		}

		if locked.Stock != nil {
			active, err := model.Query[models.Coupon]().
				WhereEq("benefit_id", locked.ID).
				WhereIn("status", []string{models.CouponGenerated, models.CouponUsed}).
				Count(ctx)
			if err != nil {
				return err
			}
			if active >= *locked.Stock {
				return ErrNoStock
			}
		}

		if locked.MaxRedemptionsPerMember != nil {
			used, err := model.Query[models.Coupon]().
				WhereEq("organization_membership_id", membership.ID).
				WhereEq("benefit_id", locked.ID).
				Count(ctx)
			if err != nil {
				return err
			}
			if used >= *locked.MaxRedemptionsPerMember {
				return ErrMemberLimit
			}
		}

		if locked.MaxRedemptionsPerDay != nil {
			today, err := startOfLocalDay(now)
			if err != nil {
				return err
			}
			usedToday, err := model.Query[models.Coupon]().
				WhereEq("organization_membership_id", membership.ID).
				WhereEq("benefit_id", locked.ID).
				Where("generated_at", ">=", today).
				Count(ctx)
			if err != nil {
				return err
			}
			if usedToday >= *locked.MaxRedemptionsPerDay {
				return ErrDailyLimit
			}
		}

		coupon, err := newCoupon(ctx, membership.ID, locked.ID, locked.CouponValidHours, now)
		if err != nil {
			return err
		}
		issued = coupon

		return nil
	})
	if err != nil {
		return nil, err
	}

	return issued, nil
}

func newCoupon(ctx context.Context, membershipID, benefitID int64, validHours int, now time.Time) (*models.Coupon, error) {
	if validHours <= 0 {
		validHours = defaultCouponHours
	}

	for attempt := 0; attempt < 5; attempt++ {
		code, err := GenerateCode()
		if err != nil {
			return nil, err
		}
		hash := Hash(code)

		exists, err := model.Query[models.Coupon]().WhereEq("code_hash", hash).Exists(ctx)
		if err != nil {
			return nil, err
		}
		if exists {
			continue
		}

		coupon := models.Coupon{
			OrganizationMembershipID: membershipID,
			BenefitID:                benefitID,
			CodeEncrypted:            crypt.NewEncrypted(code),
			CodeHash:                 hash,
			Status:                   models.CouponGenerated,
			GeneratedAt:              now,
			ExpiresAt:                now.Add(time.Duration(validHours) * time.Hour),
		}
		if err := model.Create(ctx, &coupon); err != nil {
			return nil, err
		}

		return &coupon, nil
	}

	return nil, errors.New("no se pudo generar un código único")
}

func subscriptionEnabled(ctx context.Context, organizationID int64, now time.Time) (bool, error) {
	hasTable, err := schema.HasTable(ctx, "subscriptions")
	if err != nil || !hasTable {
		return true, err
	}

	subscription, err := db.Table("subscriptions").
		WhereEq("organization_id", organizationID).
		First[struct {
		Status                 string     `db:"status"`
		TrialEndsAt            *time.Time `db:"trial_ends_at"`
		CommercialAcceptanceAt *time.Time `db:"commercial_acceptance_at"`
	}](ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	if subscription.Status == "trialing" &&
		subscription.TrialEndsAt != nil && subscription.TrialEndsAt.Before(now) &&
		subscription.CommercialAcceptanceAt == nil {
		return false, nil
	}

	return subscription.Status == "trialing" || subscription.Status == "active", nil
}

func startOfLocalDay(now time.Time) (time.Time, error) {
	location, err := time.LoadLocation("America/Asuncion")
	if err != nil {
		return time.Time{}, err
	}

	local := now.In(location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location), nil
}

func withinSchedule(schedule *models.JSON, now time.Time) bool {
	if schedule == nil || len(*schedule) == 0 {
		return true
	}

	location, err := time.LoadLocation("America/Asuncion")
	if err != nil {
		return false
	}
	local := now.In(location)

	raw, ok := (*schedule)[spanishDay(local.Weekday())]
	if !ok {
		return false
	}

	switch value := raw.(type) {
	case string:
		return withinRanges(value, local)
	case []any:
		for _, item := range value {
			if text, ok := item.(string); ok && withinRanges(text, local) {
				return true
			}
		}
	}

	return false
}

func withinRanges(ranges string, at time.Time) bool {
	minutes := at.Hour()*60 + at.Minute()

	for _, part := range strings.Split(ranges, ",") {
		start, end, ok := strings.Cut(strings.TrimSpace(part), "-")
		if !ok {
			continue
		}

		from, okFrom := clockMinutes(start)
		to, okTo := clockMinutes(end)
		if !okFrom || !okTo {
			continue
		}

		if from <= to && minutes >= from && minutes <= to {
			return true
		}
		if from > to && (minutes >= from || minutes <= to) {
			return true
		}
	}

	return false
}

func clockMinutes(value string) (int, bool) {
	hour, minute, ok := strings.Cut(strings.TrimSpace(value), ":")
	if !ok {
		return 0, false
	}

	h, err := strconv.Atoi(hour)
	if err != nil {
		return 0, false
	}
	m, err := strconv.Atoi(minute)
	if err != nil {
		return 0, false
	}

	return h*60 + m, true
}

func spanishDay(day time.Weekday) string {
	days := map[time.Weekday]string{
		time.Sunday:    "domingo",
		time.Monday:    "lunes",
		time.Tuesday:   "martes",
		time.Wednesday: "miercoles",
		time.Thursday:  "jueves",
		time.Friday:    "viernes",
		time.Saturday:  "sabado",
	}

	return days[day]
}
