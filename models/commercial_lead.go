package models

import "time"

const (
	LeadOrganization = "organization"
	LeadMerchant     = "merchant"

	LeadNew      = "new"
	LeadApproved = "approved"
	LeadRejected = "rejected"
)

type CommercialLead struct {
	ID                       int64      `json:"id"`
	Kind                     string     `json:"kind"`
	TradeName                string     `json:"trade_name"`
	LegalName                string     `json:"legal_name"`
	TaxID                    string     `json:"tax_id"`
	ContactName              string     `json:"contact_name"`
	Email                    string     `json:"email"`
	Phone                    string     `json:"phone"`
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

func (l *CommercialLead) IsPending() bool {
	return l.Status == LeadNew
}
