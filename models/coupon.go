package models

import (
	"time"
	"uuid"

	"go.laravel.com/crypt"
)

const (
	CouponGenerated = "generated"
	CouponUsed      = "used"
	CouponCancelled = "cancelled"
	// CouponExpired es un estado derivado: nunca se almacena.
	CouponExpired = "expired"
)

type Coupon struct {
	ID                       uuid.UUID               `json:"id"`
	OrganizationMembershipID int64                   `json:"organization_membership_id"`
	BenefitID                int64                   `json:"benefit_id"`
	CodeEncrypted            crypt.Encrypted[string] `json:"-"`
	CodeHash                 string                  `json:"-"`
	Status                   string                  `json:"status"`
	GeneratedAt              time.Time               `json:"generated_at"`
	ExpiresAt                time.Time               `json:"expires_at"`
	UsedAt                   *time.Time              `json:"used_at"`
	CancelledAt              *time.Time              `json:"cancelled_at"`
	CreatedAt                time.Time               `json:"created_at"`
	UpdatedAt                time.Time               `json:"updated_at"`

	OrganizationMembership *OrganizationMembership `json:"organization_membership,omitzero" model:"belongs_to"`
	Benefit                *Benefit                `json:"benefit,omitzero" model:"belongs_to"`
}

// Code devuelve el código alfanumérico descifrado.
func (c *Coupon) Code() string {
	return c.CodeEncrypted.Value
}

// IsExpired indica si un cupón generado ya venció.
func (c *Coupon) IsExpired(now time.Time) bool {
	return c.Status == CouponGenerated && !c.ExpiresAt.After(now)
}

// EffectiveStatus devuelve el estado visible, incluyendo el vencimiento derivado.
func (c *Coupon) EffectiveStatus(now time.Time) string {
	if c.IsExpired(now) {
		return CouponExpired
	}

	return c.Status
}
