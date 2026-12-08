package models

import "time"

type MerchantBranch struct {
	ID             int64     `json:"id"`
	MerchantID     int64     `json:"merchant_id"`
	Name           string    `json:"name"`
	Address        string    `json:"address"`
	City           string    `json:"city"`
	WeeklySchedule JSON      `json:"weekly_schedule"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
