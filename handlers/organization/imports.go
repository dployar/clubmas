package organization

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/memberships"
	"app/services/tenancy"
)

type ImportFileForm struct {
	File *web.Upload `json:"file"`
}

func (f *ImportFileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.File, rule.Extensions("csv", "xlsx"), rule.Max(16384)),
	)
}

// ImportsCreate muestra el formulario de importación.
func ImportsCreate(r *web.Request) *web.Response {
	organization, response := organizationForImport(r)
	if response != nil {
		return response
	}

	return inertia.Render("Organization/Members/Import", inertia.Props{"organization": organization})
}

// ImportsStore lee el archivo y devuelve la vista previa sin escribir en la base.
func ImportsStore(r *web.Request) *web.Response {
	organization, response := organizationForImport(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[ImportFileForm]()
	if err != nil {
		return web.Fail(err)
	}

	rows, problems, err := memberships.ReadBeneficiaries(form.File)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	if len(problems) > 0 {
		return inertia.Render("Organization/Members/ImportPreview", inertia.Props{
			"organization": organization,
			"preview":      memberships.Preview{FileErrors: problems},
		})
	}

	preview, err := memberships.BuildPreview(r, organization, models.CurrentUser(r.Context()), rows)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organization/Members/ImportPreview", inertia.Props{
		"organization": organization,
		"preview":      preview,
	})
}

// ImportsConfirm importa las filas válidas de una vista previa.
func ImportsConfirm(r *web.Request) *web.Response {
	organization, response := organizationForImport(r)
	if response != nil {
		return response
	}

	result, err := memberships.ConfirmImport(r, organization, r.PathValue("preview"), models.CurrentUser(r.Context()), r.IP())
	if err != nil {
		if errors.Is(err, memberships.ErrPreviewNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	r.Session().Flash("status", "Importación completada: "+strconv.Itoa(result.Created)+" altas, "+strconv.Itoa(result.Skipped)+" omitidas.")
	return web.RedirectRoute("organization.members.index")
}

// MembersBulkDeactivate da de baja membresías desde un archivo de correos.
func MembersBulkDeactivate(r *web.Request) *web.Response {
	organization, response := organizationForImport(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[ImportFileForm]()
	if err != nil {
		return web.Fail(err)
	}

	emails, err := memberships.ReadEmails(form.File)
	if err != nil {
		return web.Invalid("file", err.Error())
	}

	result, err := memberships.BulkDeactivate(r, organization, emails, models.CurrentUser(r.Context()), r.IP())
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Bajas masivas: "+strconv.Itoa(result.Deactivated)+" desactivadas, "+strconv.Itoa(len(result.Missing))+" no encontradas.")
	return web.RedirectRoute("organization.members.index")
}

func organizationForImport(r *web.Request) (*models.Organization, *web.Response) {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return nil, web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return nil, web.Fail(err)
	}

	return organization, nil
}
