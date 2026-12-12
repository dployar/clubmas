package pagination

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/pagination"
)

const (
	// DefaultPerPage es el tamaño de página del producto.
	DefaultPerPage = 20
	// MaxPerPage es el tope duro aunque el cliente pida más.
	MaxPerPage = 20
)

// PerPage normaliza el tamaño de página solicitado.
func PerPage(requested int) int {
	if requested <= 0 || requested > MaxPerPage {
		return DefaultPerPage
	}

	return requested
}

// Page arma una página de cursor a partir de los parámetros de consulta.
func Page(ctx context.Context, requested int, cursor string) pagination.Page {
	page := pagination.Page{Size: PerPage(requested)}

	if parsed, err := pagination.ParseCursor(cursor); err == nil {
		page.Cursor = parsed
	}

	return page
}

// Query pagina una consulta por cursor con orden estable.
func Query[T any](ctx context.Context, query *db.Query, page pagination.Page) (*pagination.CursorPaginator[T], error) {
	return query.CursorPaginate[T](ctx, page)
}

// CouponRow es la fila liviana que se pagina antes de hidratar los cupones.
type CouponRow struct {
	ID          string `json:"id"`
	GeneratedAt string `json:"generated_at"`
}

// CursorOf devuelve el cursor codificado o vacío cuando no hay página.
func CursorOf(cursor pagination.Cursor) string {
	if cursor.IsZero() {
		return ""
	}

	return cursor.String()
}

// IDRow es la fila mínima para paginar tablas con clave entera.
type IDRow struct {
	ID int64 `json:"id"`
}
