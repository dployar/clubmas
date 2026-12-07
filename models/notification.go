package models

import "time"

type Notification struct {
	ID             int64      `json:"id"`
	UserID         *int64     `json:"user_id"`
	RecipientEmail string     `json:"recipient_email"`
	Kind           string     `json:"kind"`
	Subject        string     `json:"subject"`
	SentAt         *time.Time `json:"sent_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
