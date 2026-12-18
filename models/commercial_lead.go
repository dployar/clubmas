package models

import "time"

const (
	LeadOrganization = "organization"
	LeadMerchant     = "merchant"

	LeadNew           = "new"
	LeadContacted     = "contacted"
	LeadQualified     = "qualified"
	LeadDemoScheduled = "demo_scheduled"
	LeadApproved      = "approved"
	LeadConverted     = "converted"
	LeadRejected      = "rejected"
	LeadDiscarded     = "discarded"
)

// LeadStatuses son los estados comerciales que puede fijar un administrador.
var LeadStatuses = []string{
	LeadNew,
	LeadContacted,
	LeadQualified,
	LeadDemoScheduled,
	LeadApproved,
	LeadConverted,
	LeadRejected,
	LeadDiscarded,
}

type CommercialLead struct {
	ID                       int64      `json:"id"`
	Kind                     string     `json:"kind"`
	TradeName                string     `json:"trade_name"`
	LegalName                string     `json:"legal_name"`
	TaxID                    string     `json:"tax_id"`
	ContactName              string     `json:"contact_name"`
	Position                 *string    `json:"position"`
	Email                    string     `json:"email"`
	Phone                    string     `json:"phone"`
	Source                   *string    `json:"source"`
	MarketingConsent         bool       `json:"marketing_consent"`
	ApproximateBeneficiaries *int       `json:"approximate_beneficiaries"`
	ProgramKind              *string    `json:"program_kind"`
	Message                  *string    `json:"message"`
	Status                   string     `json:"status"`
	ReviewedBy               *int64     `json:"reviewed_by"`
	ReviewedAt               *time.Time `json:"reviewed_at"`
	RejectionReason          *string    `json:"rejection_reason"`
	OrganizationID           *int64     `json:"organization_id"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
}

// IsPending indica que la solicitud sigue en seguimiento y puede aprobarse o
// rechazarse.
func (l *CommercialLead) IsPending() bool {
	switch l.Status {
	case LeadNew, LeadContacted, LeadQualified, LeadDemoScheduled:
		return true
	default:
		return false
	}
}
