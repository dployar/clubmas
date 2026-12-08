package auth

import (
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type sessionRow struct {
	ID           string    `json:"id"`
	IPAddress    *string   `json:"ip_address"`
	UserAgent    *string   `json:"user_agent"`
	LastActivity time.Time `json:"last_activity"`
}

func activeSessions(r *web.Request, userID int64, currentID string) ([]SessionInfo, error) {
	rows, err := db.Table("sessions").
		Select("id", "ip_address", "user_agent", "last_activity").
		WhereEq("user_id", userID).
		OrderByDesc("last_activity").
		Get[sessionRow](r)
	if err != nil {
		return nil, err
	}

	sessions := make([]SessionInfo, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, SessionInfo{
			ID:           row.ID,
			IPAddress:    row.IPAddress,
			UserAgent:    row.UserAgent,
			LastActivity: row.LastActivity,
			Current:      row.ID == currentID,
		})
	}

	return sessions, nil
}

func DestroySession(r *web.Request) *web.Response {
	user := r.User[models.User]()
	id := r.PathValue("session")

	if id == r.Session().ID() {
		inertia.Flash(r, "status", "Usá el botón de salir para cerrar esta sesión.")

		return web.Back()
	}

	if _, err := db.Table("sessions").Select("id").WhereEq("id", id).WhereEq("user_id", user.ID).Value[string](r, "id"); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	if _, err := db.Table("sessions").WhereEq("id", id).WhereEq("user_id", user.ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Cerramos esa sesión.")

	return web.Back()
}
