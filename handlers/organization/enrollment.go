package organization

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/memberships"
	"app/services/tenancy"
)

type EnrollmentForm struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *EnrollmentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

type RejectEnrollment struct {
	Reason string `json:"reason"`
}

func (f *RejectEnrollment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(500)))
}

// EnrollmentShow muestra el formulario público del enlace de afiliación.
func EnrollmentShow(r *web.Request) *web.Response {
	organization, err := organizationByEnrollmentToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	return renderEnrollment(r, organization, false)
}

// EnrollmentStore registra una solicitud pendiente desde el enlace público.
func EnrollmentStore(r *web.Request) *web.Response {
	organization, err := organizationByEnrollmentToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EnrollmentForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := memberships.RequestAccess(r, organization.EnrollmentToken, form.Name, form.Email); err != nil {
		switch {
		case errors.Is(err, memberships.ErrAlreadyMember):
			return web.Invalid("email", "Ese correo ya tiene acceso a la institución.")
		case errors.Is(err, memberships.ErrInvalidEnrollmentToken):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, memberships.ErrOrganizationInactive):
			return web.Invalid("email", "La institución no está habilitada para afiliaciones.")
		case errors.Is(err, memberships.ErrNoBenefitProgram):
			return web.Invalid("email", "La institución todavía no tiene un programa configurado.")
		default:
			return web.Fail(err)
		}
	}

	return renderEnrollment(r, organization, true)
}

// EnrollmentRequests lista las solicitudes de afiliación de la institución.
func EnrollmentRequests(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.EnrollmentRequest]().
		WhereEq("organization_id", organization.ID).
		OrderByDesc("created_at")
	if status := r.URL.Query().Get("status"); status != "" {
		query = query.WhereEq("status", status)
	}

	requests, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organization/Members/Requests", inertia.Props{
		"organization": organization,
		"requests":     requests,
		"filters":      map[string]string{"status": r.URL.Query().Get("status")},
	})
}

// EnrollmentApprove aprueba una solicitud y activa la membresía.
func EnrollmentApprove(r *web.Request) *web.Response {
	request, _, response := enrollmentForAction(r)
	if response != nil {
		return response
	}

	if err := memberships.Approve(r, request, models.CurrentUser(r), r.IP()); err != nil {
		if errors.Is(err, memberships.ErrRequestNotPending) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}

	r.Session().Flash("status", "Solicitud aprobada para "+request.Email+".")
	return web.RedirectRoute("organization.enrollment.requests")
}

// EnrollmentReject rechaza una solicitud pendiente.
func EnrollmentReject(r *web.Request) *web.Response {
	request, _, response := enrollmentForAction(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[RejectEnrollment]()
	if err != nil {
		return web.Fail(err)
	}

	if err := memberships.Reject(r, request, models.CurrentUser(r), form.Reason, r.IP()); err != nil {
		if errors.Is(err, memberships.ErrRequestNotPending) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}

	r.Session().Flash("status", "Solicitud rechazada para "+request.Email+".")
	return web.RedirectRoute("organization.enrollment.requests")
}

func enrollmentForAction(r *web.Request) (*models.EnrollmentRequest, *models.Organization, *web.Response) {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return nil, nil, web.Fail(err)
	}

	request, err := model.FromRoute[models.EnrollmentRequest](r, "enrollment")
	if err != nil {
		return nil, nil, web.Fail(err)
	}
	if request.OrganizationID != organization.ID {
		return nil, nil, web.Abort(http.StatusNotFound)
	}

	if err := auth.Authorize(r, policies.ReviewEnrollment(&request)); err != nil {
		return nil, nil, web.Fail(err)
	}

	return &request, organization, nil
}

func organizationByEnrollmentToken(r *web.Request, token string) (*models.Organization, error) {
	organization, err := model.Query[models.Organization]().WhereEq("enrollment_token", token).First(r)
	if db.IsNotFound(err) {
		return nil, &db.NotFoundError{Table: "organizations"}
	}
	if err != nil {
		return nil, err
	}

	return &organization, nil
}

func renderEnrollment(r *web.Request, organization *models.Organization, submitted bool) *web.Response {
	return inertia.Render("Auth/Enrollment", inertia.Props{
		"token":            organization.EnrollmentToken,
		"organizationName": organization.TradeName,
		"submitted":        submitted,
	})
}
