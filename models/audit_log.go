package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type AuditLog struct {
	ID           int64           `json:"id"`
	UserID       *int64          `json:"user_id"`
	Action       string          `json:"action"`
	AuditableType string         `json:"auditable_type"`
	AuditableID  int64           `json:"auditable_id"`
	Details      JSON            `json:"details"`
	IP           string          `json:"ip"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// JSON almacena un objeto JSON en una columna de texto.
type JSON map[string]any

// Value implementa driver.Valuer.
func (j JSON) Value() (driver.Value, error) {
	return json.Marshal(j)
}

// Scan implementa sql.Scanner.
func (j *JSON) Scan(value any) error {
	if value == nil {
		*j = JSON{}
		return nil
	}
	return json.Unmarshal(value.([]byte), j)
}
