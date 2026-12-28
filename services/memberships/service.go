package memberships

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
	"app/services/billing"
	"app/services/tenancy"
)

var (
	// ErrAlreadyMember indica que el correo ya tiene una membresía activa.
	ErrAlreadyMember = errors.New("el correo ya pertenece a la institución")
	// ErrInvalidEnrollmentToken indica que el enlace de afiliación no existe.
	ErrInvalidEnrollmentToken = errors.New("el enlace de afiliación no es válido")
	// ErrOrganizationInactive indica que la institución no acepta afiliaciones.
	ErrOrganizationInactive = errors.New("la institución no está habilitada")
	// ErrNoBenefitProgram indica que la institución no tiene un programa configurado.
	ErrNoBenefitProgram = errors.New("la institución no tiene un programa de beneficios")
	// ErrRequestNotPending indica que la solicitud ya fue revisada.
	ErrRequestNotPending = errors.New("la solicitud ya fue revisada")
)

const invitationLifetime = 7 * 24 * time.Hour

// Invite crea una invitación para que una persona se sume a una institución.
// Si el correo ya pertenece a una cuenta, también deja una membresía pendiente
// para que el administrador la habilite.
func Invite(ctx context.Context, organization *models.Organization, program *models.BenefitProgram, email string, inviter *models.User, ip string) (*models.Invitation, error) {
	email = normalizeEmail(email)
	if !organization.CanEnroll() {
		return nil, ErrOrganizationInactive
	}

	existing, err := findMembership(ctx, organization.ID, email)
	if err != nil {
		return nil, err
	}
	if existing != nil && existing.IsActive() {
		return nil, ErrAlreadyMember
	}

	now := date.Now(ctx)
	invitation, err := findPendingInvitation(ctx, organization.ID, email, now)
	if err != nil {
		return nil, err
	}
	if invitation == nil {
		created := models.Invitation{
			OrganizationID:   organization.ID,
			BenefitProgramID: program.ID,
			Email:            email,
			Token:            str.Random(48),
			InvitedBy:        inviter.ID,
			ExpiresAt:        now.Add(invitationLifetime),
		}
		if err := model.Create(ctx, &created); err != nil {
			return nil, err
		}
		invitation = &created
	}

	user, err := findUser(ctx, email)
	if err != nil {
		return nil, err
	}
	if user != nil {
		if existing == nil {
			membership := models.OrganizationMembership{
				BenefitProgramID: program.ID,
				OrganizationID:   organization.ID,
				UserID:           &user.ID,
				Email:            email,
				Status:           models.MembershipPending,
			}
			if err := model.Create(ctx, &membership); err != nil {
				return nil, err
			}
		}
	}

	link, err := invitationLink(ctx, invitation, user != nil)
	if err != nil {
		return nil, err
	}

	recipient := mail.Address{Name: email, Email: email}
	if user != nil {
		recipient.Name = user.Name
	}
	if err := mail.To(recipient).Queue(ctx, mails.OrganizationInvitation{
		Name:             recipient.Name,
		OrganizationName: organization.TradeName,
		URL:              link,
		ExpiresAt:        invitation.ExpiresAt,
	}); err != nil {
		return nil, err
	}

	if err := tenancy.Write(ctx, actorID(inviter), "membership.invited", "invitation", invitation.ID, map[string]any{
		"organization_id": organization.ID,
	}, ip); err != nil {
		return nil, err
	}

	return invitation, nil
}

// RequestAccess registra una solicitud pendiente a partir del enlace exclusivo
// de afiliación. El enlace por sí solo nunca concede acceso.
func RequestAccess(ctx context.Context, enrollmentToken, name, email string) (*models.EnrollmentRequest, error) {
	organization, err := model.Query[models.Organization]().
		WhereEq("enrollment_token", enrollmentToken).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrInvalidEnrollmentToken
	}
	if err != nil {
		return nil, err
	}
	if !organization.CanEnroll() {
		return nil, ErrOrganizationInactive
	}

	email = normalizeEmail(email)
	existing, err := findMembership(ctx, organization.ID, email)
	if err != nil {
		return nil, err
	}
	if existing != nil && existing.IsActive() {
		return nil, ErrAlreadyMember
	}

	pending, err := model.Query[models.EnrollmentRequest]().
		WhereEq("organization_id", organization.ID).
		WhereEq("email", email).
		WhereEq("status", models.EnrollmentPending).
		First(ctx)
	if err == nil {
		return &pending, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	program, err := firstProgram(ctx, organization.ID)
	if err != nil {
		return nil, err
	}

	request := models.EnrollmentRequest{
		OrganizationID:   organization.ID,
		BenefitProgramID: program.ID,
		Email:            email,
		Name:             strings.TrimSpace(name),
		Status:           models.EnrollmentPending,
	}
	if err := model.Create(ctx, &request); err != nil {
		return nil, err
	}

	return &request, nil
}

// Approve acepta una solicitud y deja la membresía activa.
func Approve(ctx context.Context, request *models.EnrollmentRequest, reviewer *models.User, ip string) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.EnrollmentRequest]().
			WhereEq("id", request.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}
		if locked.Status != models.EnrollmentPending {
			return ErrRequestNotPending
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, &locked, db.Values{
			"status":      models.EnrollmentApproved,
			"reviewed_by": reviewer.ID,
			"reviewed_at": now,
		}); err != nil {
			return err
		}

		user, err := findUser(ctx, locked.Email)
		if err != nil {
			return err
		}

		var userID *int64
		if user != nil {
			userID = &user.ID
		}

		membership, err := findMembershipForUpdate(ctx, locked.OrganizationID, locked.Email)
		if err != nil {
			return err
		}
		if membership == nil || !membership.IsActive() {
			if err := billing.EnsureCapacityAvailableTx(ctx, locked.OrganizationID, now); err != nil {
				return err
			}
		}
		if membership == nil {
			created := models.OrganizationMembership{
				BenefitProgramID: locked.BenefitProgramID,
				OrganizationID:   locked.OrganizationID,
				UserID:           userID,
				Email:            locked.Email,
				Status:           models.MembershipActive,
				ActivatedAt:      &now,
			}
			if err := model.Create(ctx, &created); err != nil {
				return err
			}
		} else if err := model.Update(ctx, membership, db.Values{
			"benefit_program_id": locked.BenefitProgramID,
			"user_id":            userID,
			"status":             models.MembershipActive,
			"activated_at":       now,
			"suspended_at":       nil,
			"deactivated_at":     nil,
		}); err != nil {
			return err
		}

		*request = locked

		return tenancy.Write(ctx, actorID(reviewer), "membership.approved", "enrollment_request", locked.ID, map[string]any{
			"organization_id": locked.OrganizationID,
		}, ip)
	})
	if err != nil {
		return err
	}

	organization, err := model.Query[models.Organization]().Find(ctx, request.OrganizationID)
	if err != nil {
		return err
	}

	link := config.From(ctx).App.URL + "/login"
	return mail.To(mail.Address{Name: request.Name, Email: request.Email}).Queue(ctx, mails.MembershipApproved{
		Name:             request.Name,
		OrganizationName: organization.TradeName,
		URL:              link,
	})
}

// Reject rechaza una solicitud pendiente sin crear una membresía activa.
func Reject(ctx context.Context, request *models.EnrollmentRequest, reviewer *models.User, reason string, ip string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.EnrollmentRequest]().
			WhereEq("id", request.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}
		if locked.Status != models.EnrollmentPending {
			return ErrRequestNotPending
		}

		reason = strings.TrimSpace(reason)
		if err := model.Update(ctx, &locked, db.Values{
			"status":           models.EnrollmentRejected,
			"reviewed_by":      reviewer.ID,
			"reviewed_at":      date.Now(ctx),
			"rejection_reason": reason,
		}); err != nil {
			return err
		}

		*request = locked

		return tenancy.Write(ctx, actorID(reviewer), "membership.rejected", "enrollment_request", locked.ID, map[string]any{
			"organization_id": locked.OrganizationID,
		}, ip)
	})
}

// Activate habilita una membresía pendiente, suspendida o desactivada,
// controlando la capacidad contratada de forma transaccional.
func Activate(ctx context.Context, membership *models.OrganizationMembership, actor *models.User, ip string) error {
	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.OrganizationMembership]().WhereEq("id", membership.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if !locked.IsActive() {
			if err := billing.EnsureCapacityAvailableTx(ctx, locked.OrganizationID, now); err != nil {
				return err
			}
		}
		if err := model.Update(ctx, &locked, db.Values{
			"status":         models.MembershipActive,
			"activated_at":   now,
			"suspended_at":   nil,
			"deactivated_at": nil,
		}); err != nil {
			return err
		}
		*membership = locked
		return tenancy.Write(ctx, actorID(actor), "membership.activated", "organization_membership", locked.ID, map[string]any{
			"organization_id": locked.OrganizationID,
			"status":          locked.Status,
		}, ip)
	})
}

// Suspend bloquea temporalmente una membresía activa.
func Suspend(ctx context.Context, membership *models.OrganizationMembership, actor *models.User, ip string) error {
	now := date.Now(ctx)
	return updateStatus(ctx, membership, actor, ip, "membership.suspended", db.Values{
		"status":       models.MembershipSuspended,
		"suspended_at": now,
	})
}

// Deactivate quita definitivamente el acceso de una membresía.
func Deactivate(ctx context.Context, membership *models.OrganizationMembership, actor *models.User, ip string) error {
	now := date.Now(ctx)
	return updateStatus(ctx, membership, actor, ip, "membership.deactivated", db.Values{
		"status":         models.MembershipDeactivated,
		"deactivated_at": now,
	})
}

func updateStatus(ctx context.Context, membership *models.OrganizationMembership, actor *models.User, ip, action string, values db.Values) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.OrganizationMembership]().
			WhereEq("id", membership.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, &locked, values); err != nil {
			return err
		}
		*membership = locked

		return tenancy.Write(ctx, actorID(actor), action, "organization_membership", locked.ID, map[string]any{
			"organization_id": locked.OrganizationID,
			"status":          locked.Status,
		}, ip)
	})
}

// ProgramFor devuelve el programa indicado si pertenece a la organización.
func ProgramFor(ctx context.Context, organizationID, programID int64) (*models.BenefitProgram, error) {
	program, err := model.Query[models.BenefitProgram]().
		WhereEq("id", programID).
		WhereEq("organization_id", organizationID).
		First(ctx)
	if err != nil {
		return nil, err
	}

	return &program, nil
}

func firstProgram(ctx context.Context, organizationID int64) (*models.BenefitProgram, error) {
	program, err := model.Query[models.BenefitProgram]().
		WhereEq("organization_id", organizationID).
		OrderBy("id").
		First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrNoBenefitProgram
	}
	if err != nil {
		return nil, err
	}

	return &program, nil
}

func findMembership(ctx context.Context, organizationID int64, email string) (*models.OrganizationMembership, error) {
	membership, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organizationID).
		WhereEq("email", email).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &membership, nil
}

func findMembershipForUpdate(ctx context.Context, organizationID int64, email string) (*models.OrganizationMembership, error) {
	membership, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organizationID).
		WhereEq("email", email).
		LockForUpdate().
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &membership, nil
}

func findPendingInvitation(ctx context.Context, organizationID int64, email string, now time.Time) (*models.Invitation, error) {
	invitations, err := model.Query[models.Invitation]().
		WhereEq("organization_id", organizationID).
		WhereEq("email", email).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for i := range invitations {
		if invitations[i].IsPending(now) {
			return &invitations[i], nil
		}
	}

	return nil, nil
}

func findUser(ctx context.Context, email string) (*models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func invitationLink(ctx context.Context, invitation *models.Invitation, existingUser bool) (string, error) {
	if existingUser {
		return config.From(ctx).App.URL + "/login", nil
	}

	return urls.Route(ctx, "register.invitation", "token", invitation.Token)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func actorID(actor *models.User) *int64 {
	if actor == nil {
		return nil
	}

	return &actor.ID
}
