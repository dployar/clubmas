package models

import "time"

const (
	MerchantActive   = "active"
	MerchantInactive = "inactive"
)

type Merchant struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug" db:",unique"`
	LogoPath       *string   `json:"logo_path"`
	Description    string    `json:"description"`
	ContactPhone   *string   `json:"contact_phone"`
	ContactEmail   *string   `json:"contact_email"`
	Status         string    `json:"status"`
	AvatarPublicID *string   `json:"avatar_public_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (m *Merchant) IsActive() bool {
	return m.Status == MerchantActive
}
