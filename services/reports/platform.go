package reports

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/services/billing"
)

type PlatformMetrics struct {
	AffiliatedOrganizations   int     `json:"affiliated_organizations"`
	TrialingOrganizations     int     `json:"trialing_organizations"`
	PayingOrganizations       int     `json:"paying_organizations"`
	ActiveMerchants           int     `json:"active_merchants"`
	EnabledBeneficiaries      int     `json:"enabled_beneficiaries"`
	ActiveBeneficiaries       int     `json:"active_beneficiaries"`
	CouponsGenerated          int     `json:"coupons_generated"`
	CouponsUsed               int     `json:"coupons_used"`
	MonthlyRecurringRevenue   int64   `json:"monthly_recurring_revenue"`
	TrialConversion           float64 `json:"trial_conversion"`
	OrganizationCancellations int     `json:"organization_cancellations"`
}

// Platform agrega los indicadores de la administración general.
func Platform(ctx context.Context) (*PlatformMetrics, error) {
	now := date.Now(ctx)
	metrics := &PlatformMetrics{}

	metrics.AffiliatedOrganizations, _ = model.Query[models.Organization]().Count(ctx)
	metrics.ActiveMerchants, _ = model.Query[models.Merchant]().WhereEq("status", models.MerchantActive).Count(ctx)
	metrics.EnabledBeneficiaries, _ = model.Query[models.OrganizationMembership]().WhereEq("status", models.MembershipActive).Count(ctx)
	metrics.ActiveBeneficiaries, _ = model.Query[models.OrganizationMembership]().
		WhereEq("status", models.MembershipActive).
		WhereNotNull("user_id").
		Count(ctx)
	metrics.CouponsGenerated, _ = model.Query[models.Coupon]().Count(ctx)
	metrics.CouponsUsed, _ = model.Query[models.Coupon]().WhereEq("status", models.CouponUsed).Count(ctx)

	subscriptions, err := model.Query[models.Subscription]().Get(ctx)
	if err != nil {
		return nil, err
	}

	trials := 0
	paying := 0
	for _, subscription := range subscriptions {
		switch subscription.EffectiveStatus(now) {
		case models.SubscriptionTrialing:
			metrics.TrialingOrganizations++
			trials++
		case models.SubscriptionActive:
			metrics.PayingOrganizations++
			paying++
			members, err := model.Query[models.OrganizationMembership]().
				WhereEq("organization_id", subscription.OrganizationID).
				WhereEq("status", models.MembershipActive).
				Count(ctx)
			if err != nil {
				return nil, err
			}

			kind := ""
			if program, err := model.Query[models.BenefitProgram]().
				WhereEq("organization_id", subscription.OrganizationID).
				OrderBy("id").
				First(ctx); err == nil {
				kind = program.Kind
			}
			price, err := billing.PricePerMember(ctx, subscription.OrganizationID, kind, now)
			if err != nil {
				return nil, err
			}
			metrics.MonthlyRecurringRevenue += int64(members) * price
		case models.SubscriptionCancelled:
			metrics.OrganizationCancellations++
		}
	}

	if trials+paying > 0 {
		metrics.TrialConversion = float64(paying) / float64(trials+paying) * 100
	}

	return metrics, nil
}
