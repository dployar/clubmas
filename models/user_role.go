package models

import "time"

type UserRole struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	RoleID         int64     `json:"role_id"`
	OrganizationID *int64    `json:"organization_id"`
	MerchantID     *int64    `json:"merchant_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
	Role *Role `json:"role,omitzero" model:"belongs_to"`
}
