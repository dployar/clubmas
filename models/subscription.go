package models

import "time"

const (
	SubscriptionPending   = "pending"
	SubscriptionTrialing  = "trialing"
	SubscriptionActive    = "active"
	SubscriptionSuspended = "suspended"
	SubscriptionCancelled = "cancelled"
	// SubscriptionExpired es un estado derivado: nunca se almacena.
	SubscriptionExpired = "expired"

	// BillingIntervalMonthly factura un período por mes.
	BillingIntervalMonthly = "monthly"
	// BillingIntervalAnnual factura un único período de doce meses.
	BillingIntervalAnnual = "annual"
)

var subscriptionTransitions = map[string][]string{
	SubscriptionPending:   {SubscriptionTrialing, SubscriptionCancelled},
	SubscriptionTrialing:  {SubscriptionActive, SubscriptionSuspended, SubscriptionCancelled},
	SubscriptionActive:    {SubscriptionSuspended, SubscriptionCancelled},
	SubscriptionSuspended: {SubscriptionActive, SubscriptionCancelled},
	SubscriptionCancelled: {},
}

type Subscription struct {
	ID                     int64      `json:"id"`
	OrganizationID         int64      `json:"organization_id" db:",unique"`
	Status                 string     `json:"status"`
	TrialStartedAt         *time.Time `json:"trial_started_at"`
	TrialEndsAt            *time.Time `json:"trial_ends_at"`
	CommercialAcceptanceAt *time.Time `json:"commercial_acceptance_at"`
	AcceptedBy             *int64     `json:"accepted_by"`
	AcceptedPricePerMember *int64     `json:"accepted_price_per_member"`
	BillingStartsOn        *time.Time `json:"billing_starts_on"`
	BillingInterval        string     `json:"billing_interval" db:",default"`
	ProtectedUntil         *time.Time `json:"protected_until"`
	TermsSnapshot          *JSON      `json:"terms_snapshot"`
	AnnualPrepaidAt        *time.Time `json:"annual_prepaid_at"`
	CutoffDay              int        `json:"cutoff_day"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`

	Organization *Organization `json:"organization,omitzero" model:"belongs_to"`
}

// EffectiveStatus aplica el vencimiento derivado de la prueba sin escribir en la base.
func (s *Subscription) EffectiveStatus(now time.Time) string {
	if s.Status == SubscriptionTrialing && s.TrialEndsAt != nil && !s.TrialEndsAt.After(now) && s.CommercialAcceptanceAt == nil {
		return SubscriptionExpired
	}

	return s.Status
}

// IsEnabled indica si la suscripción habilita los beneficios.
func (s *Subscription) IsEnabled(now time.Time) bool {
	status := s.EffectiveStatus(now)
	return status == SubscriptionTrialing || status == SubscriptionActive
}

// CanTransitionTo indica si el cambio de estado está permitido.
func (s *Subscription) CanTransitionTo(status string) bool {
	for _, allowed := range subscriptionTransitions[s.Status] {
		if allowed == status {
			return true
		}
	}

	return false
}
