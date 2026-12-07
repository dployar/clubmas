package models

import "time"

type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name" db:",unique"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
