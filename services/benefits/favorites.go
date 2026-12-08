package benefits

import (
	"context"

	"go.laravel.com/db"
)

// IsFavorite indica si el beneficiario guardó el beneficio.
func IsFavorite(ctx context.Context, userID, benefitID int64) (bool, error) {
	return db.Table("favorites").
		WhereEq("user_id", userID).
		WhereEq("benefit_id", benefitID).
		Exists(ctx)
}

// AddFavorite guarda un beneficio para el beneficiario.
func AddFavorite(ctx context.Context, userID, benefitID int64) error {
	_, err := db.Table("favorites").InsertOrIgnore(ctx, db.Values{
		"user_id":    userID,
		"benefit_id": benefitID,
	})

	return err
}

// RemoveFavorite quita un beneficio guardado.
func RemoveFavorite(ctx context.Context, userID, benefitID int64) error {
	_, err := db.Table("favorites").
		WhereEq("user_id", userID).
		WhereEq("benefit_id", benefitID).
		Delete(ctx)

	return err
}
