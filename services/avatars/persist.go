package avatars

import (
	"context"

	"go.laravel.com/db"
)

// SaveConditional actualiza avatar_public_id solo si la referencia previa
// coincide, para evitar que reemplazos concurrentes dejen recursos huérfanos o
// sobrescriban un cambio más reciente.
func SaveConditional(ctx context.Context, table string, id int64, previous, publicID string) error {
	query := db.Table(table).WhereEq("id", id)
	if previous == "" {
		query = query.WhereNull("avatar_public_id")
	} else {
		query = query.WhereEq("avatar_public_id", previous)
	}

	var value any
	if publicID != "" {
		value = publicID
	}
	affected, err := query.Update(ctx, db.Values{"avatar_public_id": value})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrConflict
	}
	return nil
}
