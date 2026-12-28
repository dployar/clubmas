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

	BillingAnchorDayOne      = "day_1"
	BillingAnchorAnniversary = "contract_anniversary"

	RenewalExpressOnly    = "express_only"
	RenewalExpressRenewal = "express_renewal"
)

var subscriptionTransitions = map[string][]string{
	SubscriptionPending:   {SubscriptionTrialing, SubscriptionCancelled},
	SubscriptionTrialing:  {SubscriptionActive, SubscriptionSuspended, SubscriptionCancelled},
	SubscriptionActive:    {SubscriptionSuspended, SubscriptionCancelled},
	SubscriptionSuspended: {SubscriptionActive, SubscriptionCancelled},
	SubscriptionCancelled: {},
}

type Subscription struct {
	ID                           int64      `json:"id"`
	OrganizationID               int64      `json:"organization_id" db:",unique"`
	Status                       string     `json:"status"`
	TrialStartedAt               *time.Time `json:"trial_started_at"`
	TrialEndsAt                  *time.Time `json:"trial_ends_at"`
	CommercialAcceptanceAt       *time.Time `json:"commercial_acceptance_at"`
	AcceptedBy                   *int64     `json:"accepted_by"`
	AcceptedPricePerMember       *int64     `json:"accepted_price_per_member"`
	BillingStartsOn              *time.Time `json:"billing_starts_on"`
	BillingInterval              string     `json:"billing_interval" db:",default"`
	ProtectedUntil               *time.Time `json:"protected_until"`
	TermsSnapshot                *JSON      `json:"terms_snapshot"`
	AnnualPrepaidAt              *time.Time `json:"annual_prepaid_at"`
	CutoffDay                    int        `json:"cutoff_day"`
	BillingAnchor                string     `json:"billing_anchor" db:",default"`
	ContractStartedOn            *time.Time `json:"contract_started_on,omitempty"`
	ContractEndsOn               *time.Time `json:"contract_ends_on,omitempty"`
	AdditionalCapacity           int        `json:"additional_capacity"`
	ScheduledAdditionalCapacity  *int       `json:"scheduled_additional_capacity,omitempty"`
	ScheduledCapacityEffectiveOn *time.Time `json:"scheduled_capacity_effective_on,omitempty"`
	CancellationRequestedAt      *time.Time `json:"cancellation_requested_at,omitempty"`
	CancellationEffectiveOn      *time.Time `json:"cancellation_effective_on,omitempty"`
	RenewalMode                  string     `json:"renewal_mode" db:",default"`
	TrialConsumed                bool       `json:"trial_consumed" db:",default"`
	CreatedAt                    time.Time  `json:"created_at"`
	UpdatedAt                    time.Time  `json:"updated_at"`

	Organization *Organization `json:"organization,omitzero" model:"belongs_to"`
}

// EffectiveStatus aplica el vencimiento derivado de la prueba y la cancelación
// programada sin escribir en la base.
func (s *Subscription) EffectiveStatus(now time.Time) string {
	if s.Status == SubscriptionTrialing && s.TrialEndsAt != nil && !s.TrialEndsAt.After(now) && s.CommercialAcceptanceAt == nil {
		return SubscriptionExpired
	}
	if s.Status == SubscriptionActive && s.CancellationEffectiveOn != nil && !now.Before(*s.CancellationEffectiveOn) {
		return SubscriptionCancelled
	}

	return s.Status
}

// ContractualState separa el estado contractual del financiero y del acceso.
func (s *Subscription) ContractualState(now time.Time) string {
	if s.Status == SubscriptionTrialing && (s.TrialEndsAt == nil || s.TrialEndsAt.After(now)) {
		return "trial"
	}
	if s.CommercialAcceptanceAt == nil {
		if s.Status == SubscriptionTrialing {
			return "trial_expired"
		}
		return "pending_activation"
	}
	status := s.EffectiveStatus(now)
	if status == SubscriptionCancelled || status == SubscriptionExpired {
		return "finished"
	}
	return "active"
}

// AccessState refleja si el servicio está habilitado o restringido.
func (s *Subscription) AccessState(now time.Time) string {
	if s.IsEnabled(now) {
		return "enabled"
	}
	switch s.EffectiveStatus(now) {
	case SubscriptionSuspended:
		return "suspended"
	case SubscriptionCancelled, SubscriptionExpired:
		return "finished"
	default:
		return "restricted"
	}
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
