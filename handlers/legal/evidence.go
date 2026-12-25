package legal

import (
	"bytes"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/legalacceptance"
)

// ExportForm acota la generación de evidencia a un único tenant.
type ExportForm struct {
	OrganizationID *int64  `json:"organization_id"`
	MerchantID     *int64  `json:"merchant_id"`
	DocumentID     *string `json:"document_id"`
	EventType      *string `json:"event_type"`
}

func (f *ExportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DocumentID, rule.Max(32)),
		rule.Field(&f.EventType, rule.Max(48)),
	)
}

// ExportCreate genera una exportación persistente y auditada (POST) y entrega
// un token de descarga de un solo uso al administrador autorizado.
func ExportCreate(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil || !user.IsSuperadmin {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[ExportForm]()
	if err != nil {
		return web.Fail(err)
	}
	export, err := legalacceptance.GenerateExport(r.Context(), user.ID, legalacceptance.ExportFilter{
		OrganizationID: form.OrganizationID,
		MerchantID:     form.MerchantID,
		DocumentID:     form.DocumentID,
		EventType:      form.EventType,
	}, r.IP())
	if err != nil {
		return web.Abortf(errorStatus(err), "%s", err.Error())
	}
	return web.JSON(map[string]any{
		"id":              export.ID,
		"requested_by":    export.RequestedBy,
		"organization_id": export.OrganizationID,
		"merchant_id":     export.MerchantID,
		"sha256":          export.SHA256,
		"row_count":       export.RowCount,
		"expires_at":      export.ExpiresAt,
		"download_token":  export.DownloadToken,
	}).WithStatus(http.StatusCreated)
}

// ExportDownload exige autorización del mismo administrador y token vigente.
func ExportDownload(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil || !user.IsSuperadmin {
		return web.Abort(http.StatusForbidden)
	}
	token := r.URL.Query().Get("token")
	payload, sha, err := legalacceptance.DownloadPayload(r.Context(), idFromRoute(r, "export"), user.ID, token)
	if err != nil {
		return web.Abortf(errorStatus(err), "%s", err.Error())
	}
	return web.Attachment("evidencia-legal.json", bytes.NewReader(payload)).
		WithHeader("X-Evidence-SHA256", sha)
}
