package organization

import (
	"encoding/csv"
	"io"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/tenancy"
)

// MembersExport descarga en CSV los beneficiarios de la institución.
func MembersExport(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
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

	search := strings.TrimSpace(r.URL.Query().Get("buscar"))
	if search != "" {
		query = query.WhereLike("email", "%"+search+"%", false)
	}
	if status := r.URL.Query().Get("estado"); status != "" {
		query = query.WhereEq("status", status)
	}

	members, err := query.Get(r)
	if err != nil {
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
			if err := writer.Write([]string{member.Email, name, member.Status, activated}); err != nil {
				return err
			}
		}

		writer.Flush()
		return writer.Error()
	})
}
