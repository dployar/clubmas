package middleware

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/access"
)

// SubscriptionActive exige que al menos una membresía activa del usuario
// pertenezca a una institución con la suscripción habilitada. Se aplica solo a
// catálogo, favoritos, comercios y emisión de cupones: los cupones ya emitidos y
// el perfil siguen accesibles.
func SubscriptionActive(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	enabled, err := access.AnyEnabledMembership(r.Context(), user)
	if err != nil {
		return web.Fail(err)
	}
	if !enabled {
		if r.Method == http.MethodGet {
			return inertia.Render("Beneficiary/Suspended").WithStatus(http.StatusForbidden)
		}

		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
