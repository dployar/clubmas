package models

import "time"

const (
	OrganizationCompany     = "company"
	OrganizationInstitution = "institution"
	OrganizationCooperative = "cooperative"

	OrganizationPending   = "pending"
	OrganizationActive    = "active"
	OrganizationSuspended = "suspended"
	OrganizationCancelled = "cancelled"
)

type Organization struct {
	ID                       int64     `json:"id"`
	Kind                     string    `json:"kind"`
	TradeName                string    `json:"trade_name"`
	LegalName                string    `json:"legal_name"`
	TaxID                    string    `json:"tax_id"`
	ContactName              string    `json:"contact_name"`
	Email                    string    `json:"email" db:",unique"`
	Phone                    string    `json:"phone"`
	Status                   string    `json:"status"`
	ApproximateBeneficiaries *int      `json:"approximate_beneficiaries"`
	EnrollmentToken          string    `json:"enrollment_token" db:",unique"`
	AvatarPublicID           *string   `json:"avatar_public_id"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`

	BenefitPrograms    []BenefitProgram         `json:"benefit_programs,omitzero" model:"has_many"`
	Memberships        []OrganizationMembership `json:"memberships,omitzero" model:"has_many"`
	Invitations        []Invitation             `json:"invitations,omitzero" model:"has_many"`
	EnrollmentRequests []EnrollmentRequest      `json:"enrollment_requests,omitzero" model:"has_many"`
}

func (o *Organization) IsActive() bool {
	return o.Status == OrganizationActive
}

// CanEnroll indica si la organización acepta solicitudes por su enlace de afiliación.
func (o *Organization) CanEnroll() bool {
	return o.Status == OrganizationActive || o.Status == OrganizationPending
}
