package organization

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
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

type InviteMember struct {
	Email            string `json:"email" transform:"lowercase"`
	BenefitProgramID int64  `json:"benefit_program_id"`
}

func (f *InviteMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.BenefitProgramID, rule.Required),
	)
}

// InvitationsIndex lista las invitaciones emitidas por la institución actual.
func InvitationsIndex(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return web.Fail(err)
	}

	invitations, err := model.Query[models.Invitation]().
		WhereEq("organization_id", organization.ID).
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organization/Members/Invite", inertia.Props{
		"organization": organization,
		"invitations":  invitations,
		"programs":     []models.BenefitProgram{},
	})
}

// InvitationsResend renueva el token y el vencimiento de una invitación pendiente.
func InvitationsResend(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return web.Fail(err)
	}

	invitation, err := model.FromRoute[models.Invitation](r, "invitation")
	if err != nil {
		return web.Fail(err)
	}
	if invitation.OrganizationID != organization.ID {
		return web.Abort(http.StatusNotFound)
	}
	if invitation.AcceptedAt != nil {
		return web.Invalid("invitation", "La invitación ya fue aceptada.")
	}

	actor := models.CurrentUser(r.Context())
	if _, err := memberships.Invite(r, organization, &models.BenefitProgram{ID: invitation.BenefitProgramID}, invitation.Email, actor, r.IP()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Reenviamos la invitación.")

	return web.Back()
}

// InvitationsCreate muestra el formulario de invitación.
func InvitationsCreate(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return web.Fail(err)
	}

	programs, err := model.Query[models.BenefitProgram]().WhereEq("organization_id", organization.ID).OrderBy("kind").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Organization/Members/Invite", inertia.Props{
		"organization": organization,
		"programs":     programs,
		"invitations":  []models.Invitation{},
	})
}

// InvitationsStore envía una invitación a un beneficiario.
func InvitationsStore(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[InviteMember]()
	if err != nil {
		return web.Fail(err)
	}

	program, err := memberships.ProgramFor(r, organization.ID, form.BenefitProgramID)
	if err != nil {
		return web.Invalid("benefit_program_id", "El programa no pertenece a tu institución.")
	}

	if _, err := memberships.Invite(r, organization, program, form.Email, models.CurrentUser(r), r.IP()); err != nil {
		switch {
		case errors.Is(err, memberships.ErrAlreadyMember):
			return web.Invalid("email", "Ese correo ya es miembro activo de la institución.")
		case errors.Is(err, memberships.ErrOrganizationInactive):
			return web.Invalid("email", "La institución no está habilitada para afiliar miembros.")
		default:
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("organization.invitations.index")
}
