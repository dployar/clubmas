package models

import "time"

// ContractualRepresentation autoriza explícitamente a un usuario a representar
// contractualmente a una organización o comercio. El historial se conserva; la
// revocación no invalida aceptaciones pasadas.
type ContractualRepresentation struct {
	ID               int64      `json:"id"`
	UserID           int64      `json:"user_id"`
	OrganizationID   *int64     `json:"organization_id,omitempty"`
	MerchantID       *int64     `json:"merchant_id,omitempty"`
	Scope            string     `json:"scope"`
	GrantedBy        int64      `json:"granted_by"`
	GrantedAt        time.Time  `json:"granted_at"`
	RevokedBy        *int64     `json:"revoked_by,omitempty"`
	RevokedAt        *time.Time `json:"revoked_at,omitempty"`
	RevocationReason *string    `json:"revocation_reason,omitempty"`
	Reason           *string    `json:"reason,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}
