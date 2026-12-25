package legal

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/legalacceptance"
)

// ConsentCenterPage muestra el centro de consentimientos y el historial de
// versiones aceptadas del usuario autenticado, sin bloquear el acceso por
// documentos legales no aprobados.
func ConsentCenterPage(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Abortf(403, "Sesión no disponible.")
	}
	events, err := model.Query[models.LegalAcceptanceEvent]().
		WhereEq("actor_user_id", user.ID).
		OrderByDesc("occurred_at").
		Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Legal/ConsentCenter", inertia.Props{
		"events": events,
		"consents": []map[string]any{
			{"scope": models.ConsentMarketing, "label": "Comunicaciones comerciales", "required": false},
			{"scope": models.ConsentCookies, "label": "Cookies analíticas y de medición", "required": false},
		},
	})
}

// AcceptPage presenta el texto exacto, aprobado y vigente de un documento.
func AcceptPage(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Abortf(403, "Sesión no disponible.")
	}
	documentID := r.PathValue("documentId")
	version, err := legalacceptance.Current(r.Context(), documentID, date.Now(r))
	if err != nil {
		return web.Abortf(404, "Documento legal no disponible.")
	}
	return inertia.Render("Legal/Accept", inertia.Props{
		"document": version,
	})
}
