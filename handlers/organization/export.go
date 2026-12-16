package organization

import (
	"encoding/csv"
	"io"
	"net/http"
	"strings"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/tenancy"
)

// MembersExport descarga en CSV los beneficiarios de la institución.
func MembersExport(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	organization, err := tenancy.CurrentOrganization(r, user)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organization.ID).
		With("user").
		OrderBy("email")

	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search != "" {
		query = query.WhereLike("email", "%"+search+"%", false)
	}
	if status := r.URL.Query().Get("status"); status != "" {
		query = query.WhereEq("status", status)
	}

	const maxRows = 5000
	members, err := query.Limit(maxRows + 1).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if len(members) > maxRows {
		return web.Abortf(http.StatusUnprocessableEntity, "Acotá la búsqueda para exportar hasta 5000 beneficiarios.")
	}
	if err := tenancy.Write(r.Context(), &user.ID, "organization.members.exported", "organization", organization.ID, map[string]any{"rows": len(members)}, r.IP()); err != nil {
		return web.Fail(err)
	}

	return web.StreamDownload("beneficiarios.csv", func(w io.Writer) error {
		writer := csv.NewWriter(w)
		if err := writer.Write([]string{"email", "nombre", "estado", "alta"}); err != nil {
			return err
		}

		for _, member := range members {
			name := ""
			if member.User != nil {
				name = member.User.Name
			}
			activated := ""
			if member.ActivatedAt != nil {
				activated = member.ActivatedAt.Format("2006-01-02")
			}
			if err := writer.Write([]string{safeCSVText(member.Email), safeCSVText(name), member.Status, activated}); err != nil {
				return err
			}
		}

		writer.Flush()
		return writer.Error()
	}).WithHeader("Cache-Control", "no-store")
}

// safeCSVText keeps untrusted values as text in spreadsheet applications.
func safeCSVText(value string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, value)
	switch text := strings.TrimLeftFunc(value, unicode.IsSpace); {
	case strings.HasPrefix(text, "="), strings.HasPrefix(text, "+"), strings.HasPrefix(text, "-"), strings.HasPrefix(text, "@"):
		return "'" + value
	}
	return value
}
