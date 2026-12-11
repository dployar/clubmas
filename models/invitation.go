package models

import "time"

type Invitation struct {
	ID               int64      `json:"id"`
	OrganizationID   int64      `json:"organization_id"`
	BenefitProgramID int64      `json:"benefit_program_id"`
	Email            string     `json:"email"`
	Token            string     `json:"token"`
	InvitedBy        int64      `json:"invited_by"`
	ExpiresAt        time.Time  `json:"expires_at"`
	AcceptedAt       *time.Time `json:"accepted_at"`
	Role             *string    `json:"role"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Organization   *Organization   `json:"organization,omitzero" model:"belongs_to"`
	BenefitProgram *BenefitProgram `json:"benefit_program,omitzero" model:"belongs_to"`
	Inviter        *User           `json:"inviter,omitzero" model:"belongs_to,foreign_key=invited_by"`
}

func (i *Invitation) IsPending(now time.Time) bool {
	return i.AcceptedAt == nil && i.ExpiresAt.After(now)
}
