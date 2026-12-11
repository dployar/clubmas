package models

import "time"

type SiteSetting struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key" db:",unique"`
	Value     JSON      `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
