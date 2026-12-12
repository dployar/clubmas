package auth

import (
	"context"
	"strings"

	goauth "go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Register struct {
	Token    string `json:"token"`
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func ShowRegistration(r *web.Request) *web.Response {
	invitation, ok, err := findPendingInvitation(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		reason := "expired"
		if found, foundOK, findErr := findInvitation(r, r.PathValue("token")); findErr == nil && foundOK && found.AcceptedAt != nil {
			reason = "accepted"
		}

		return inertia.Render("Auth/InvitationExpired", inertia.Props{
			"reason": reason,
			"token":  r.PathValue("token"),
		})
	}

	return inertia.Render("Auth/Register", inertia.Props{
		"token": invitation.Token,
		"email": invitation.Email,
	})
}

func ShowRegister(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{
		"token": "",
		"email": "",
	})
}

func StoreRegistration(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	invitation, ok, err := findPendingInvitation(r, form.Token)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Invalid("token", "La invitación no es válida o venció.")
	}
	if !strings.EqualFold(invitation.Email, form.Email) {
		return web.Invalid("email", "El correo no coincide con la invitación.")
	}

	if _, err := model.Query[models.User]().Where("email", "=", form.Email).First(r); err == nil {
		return web.Invalid("email", "Ya existe una cuenta con ese correo.")
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, invitation, db.Values{"accepted_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	if err := activateInvitedMembership(r, invitation, &user); err != nil {
		return web.Fail(err)
	}

	if err := assignInvitedRole(r, invitation, &user); err != nil {
		return web.Fail(err)
	}

	if err := goauth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if err := sendVerification(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("verification.notice")
}

// findInvitation busca una invitación por token, sin importar su estado.
func findInvitation(r *web.Request, token string) (*models.Invitation, bool, error) {
	if token == "" {
		return nil, false, nil
	}

	invitation, err := model.Query[models.Invitation]().Where("token", "=", token).First(r)
	if db.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return &invitation, true, nil
}

func findPendingInvitation(r *web.Request, token string) (*models.Invitation, bool, error) {
	if token == "" {
		return nil, false, nil
	}

	invitation, err := model.Query[models.Invitation]().Where("token", "=", token).First(r)
	if db.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return &invitation, invitation.IsPending(date.Now(r)), nil
}

// activateInvitedMembership habilita la membresía de una invitación directa
// cuando el beneficiario completa su registro.
func activateInvitedMembership(ctx context.Context, invitation *models.Invitation, user *models.User) error {
	if invitation.OrganizationID == 0 || invitation.BenefitProgramID == 0 {
		return nil
	}

	now := date.Now(ctx)
	membership, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", invitation.OrganizationID).
		WhereEq("email", user.Email).
		First(ctx)
	if db.IsNotFound(err) {
		return model.Create(ctx, &models.OrganizationMembership{
			BenefitProgramID: invitation.BenefitProgramID,
			OrganizationID:   invitation.OrganizationID,
			UserID:           &user.ID,
			Email:            user.Email,
			Status:           models.MembershipActive,
			ActivatedAt:      &now,
		})
	}
	if err != nil {
		return err
	}

	return model.Update(ctx, &membership, db.Values{
		"benefit_program_id": invitation.BenefitProgramID,
		"user_id":            user.ID,
		"status":             models.MembershipActive,
		"activated_at":       now,
		"suspended_at":       nil,
		"deactivated_at":     nil,
	})
}

// assignInvitedRole otorga el rol indicado por la invitación, como el de
// administrador empresarial de una solicitud comercial aprobada.
func assignInvitedRole(ctx context.Context, invitation *models.Invitation, user *models.User) error {
	if invitation.Role == nil || *invitation.Role == "" || invitation.OrganizationID == 0 {
		return nil
	}

	role, err := model.Query[models.Role]().WhereEq("name", *invitation.Role).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	exists, err := model.Query[models.UserRole]().
		WhereEq("user_id", user.ID).
		WhereEq("role_id", role.ID).
		WhereEq("organization_id", invitation.OrganizationID).
		Exists(ctx)
	if err != nil || exists {
		return err
	}

	organizationID := invitation.OrganizationID
	return model.Create(ctx, &models.UserRole{
		UserID:         user.ID,
		RoleID:         role.ID,
		OrganizationID: &organizationID,
	})
}
