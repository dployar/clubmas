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
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (i *Invitation) IsPending(now time.Time) bool {
	return i.AcceptedAt == nil && i.ExpiresAt.After(now)
}
