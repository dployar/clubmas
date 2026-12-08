package models

import "time"

type Category struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name" db:",unique"`
	Slug      string    `json:"slug" db:",unique"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
