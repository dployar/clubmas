package models

import "time"

const (
	EnrollmentPending  = "pending"
	EnrollmentApproved = "approved"
	EnrollmentRejected = "rejected"
)

type EnrollmentRequest struct {
	ID               int64      `json:"id"`
	OrganizationID   int64      `json:"organization_id"`
	BenefitProgramID int64      `json:"benefit_program_id"`
	Email            string     `json:"email"`
	Name             string     `json:"name"`
	Status           string     `json:"status"`
	ReviewedBy       *int64     `json:"reviewed_by"`
	ReviewedAt       *time.Time `json:"reviewed_at"`
	RejectionReason  *string    `json:"rejection_reason"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Organization   *Organization   `json:"organization,omitzero" model:"belongs_to"`
	BenefitProgram *BenefitProgram `json:"benefit_program,omitzero" model:"belongs_to"`
	Reviewer       *User           `json:"reviewer,omitzero" model:"belongs_to,foreign_key=reviewed_by"`
}
