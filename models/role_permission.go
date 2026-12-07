package models

import "time"

type RolePermission struct {
	ID            int64     `json:"id"`
	RoleID        int64     `json:"role_id"`
	PermissionID  int64     `json:"permission_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
