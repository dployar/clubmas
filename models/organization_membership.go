package models

import "time"

const (
	MembershipPending     = "pending"
	MembershipActive      = "active"
	MembershipSuspended   = "suspended"
	MembershipDeactivated = "deactivated"
	MembershipExpired     = "expired"
)

type OrganizationMembership struct {
	ID               int64      `json:"id"`
	BenefitProgramID int64      `json:"benefit_program_id"`
	OrganizationID   int64      `json:"organization_id"`
	UserID           *int64     `json:"user_id"`
	Email            string     `json:"email"`
	Status           string     `json:"status"`
	ActivatedAt      *time.Time `json:"activated_at"`
	SuspendedAt      *time.Time `json:"suspended_at"`
	DeactivatedAt    *time.Time `json:"deactivated_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Organization   *Organization   `json:"organization,omitzero" model:"belongs_to"`
	BenefitProgram *BenefitProgram `json:"benefit_program,omitzero" model:"belongs_to"`
	User           *User           `json:"user,omitzero" model:"belongs_to"`
}

// CanUseCoupons indica si la membresía habilita generar o canjear cupones.
func (m *OrganizationMembership) CanUseCoupons() bool {
	return m.Status == MembershipActive
}

// IsActive indica si la membresía se encuentra activa.
func (m *OrganizationMembership) IsActive() bool {
	return m.Status == MembershipActive
}
