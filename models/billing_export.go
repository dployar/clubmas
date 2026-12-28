package models

import "time"

type BillingExport struct {
	ID                int64      `json:"id"`
	RequestedBy       int64      `json:"requested_by"`
	OrganizationID    int64      `json:"organization_id"`
	Filters           JSON       `json:"filters"`
	SHA256            string     `json:"sha256"`
	RowCount          int        `json:"row_count"`
	DownloadTokenHash string     `json:"-"`
	ExpiresAt         time.Time  `json:"expires_at"`
	DownloadedAt      *time.Time `json:"downloaded_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
