package models

import "time"

// AvatarCleanupTask registra una eliminación externa de avatar pendiente de
// reintento. No contiene datos personales: solo el public_id opaco.
type AvatarCleanupTask struct {
	ID        int64     `json:"id"`
	PublicID  string    `json:"public_id" db:",unique"`
	Reason    string    `json:"reason"`
	Attempts  int       `json:"attempts"`
	LastError *string   `json:"last_error"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
