package models

// Favorite marca un beneficio guardado por un beneficiario.
type Favorite struct {
	UserID    int64 `json:"user_id"`
	BenefitID int64 `json:"benefit_id"`
}
