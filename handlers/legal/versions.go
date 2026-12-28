package legal

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/services/legalacceptance"
)

// DocumentCurrent devuelve el snapshot exacto, aprobado y vigente de un documento,
// verificando su SHA-256 antes de responder.
func DocumentCurrent(r *web.Request) *web.Response {
	documentID := r.PathValue("documentId")
	version, err := legalacceptance.Current(r.Context(), documentID, date.Now(r))
	if err != nil {
		return web.Abortf(404, "Documento legal no disponible.")
	}
	return web.JSON(version)
}
