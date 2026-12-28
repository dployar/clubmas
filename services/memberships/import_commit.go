package memberships

import (
	"context"
	"errors"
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

var ErrPreviewNotFound = errors.New("la vista previa no existe o venció")

type CommitResult struct {
	Created         int `json:"created"`
	Skipped         int `json:"skipped"`
	Invalid         int `json:"invalid"`
	InvitationsSent int `json:"invitations_sent"`
}

// ConfirmImport procesa únicamente las filas válidas de una vista previa.
func ConfirmImport(ctx context.Context, organization *models.Organization, token string, actor *models.User, ip string) (*CommitResult, error) {
	preview, err := LoadPreview(ctx, organization.ID, token)
	if err != nil {
		return nil, err
	}

	program, err := firstProgram(ctx, organization.ID)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	result := &CommitResult{Invalid: preview.InvalidRows}

	for _, row := range preview.Rows {
		if !row.Valid {
			continue
		}

		existing, err := findMembership(ctx, organization.ID, row.Email)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			result.Skipped++
			continue
		}

		pending, err := findPendingInvitation(ctx, organization.ID, row.Email, now)
		if err != nil {
			return nil, err
		}
		if pending != nil {
			result.Skipped++
			continue
		}

		user, err := findUser(ctx, row.Email)
		if err != nil {
			return nil, err
		}
		if user != nil && row.Phone != "" && user.Phone == nil {
			if err := model.Update(ctx, user, db.Values{"phone": row.Phone}); err != nil {
				return nil, err
			}
		}

		if user != nil && user.EmailVerifiedAt != nil {
			if err := billing.EnsureCapacityAvailable(ctx, organization.ID, now); err != nil {
				return nil, err
			}
			membership := models.OrganizationMembership{
				BenefitProgramID: program.ID,
				OrganizationID:   organization.ID,
				UserID:           &user.ID,
				Email:            row.Email,
				Status:           models.MembershipActive,
				ActivatedAt:      &now,
			}
			if err := model.Create(ctx, &membership); err != nil {
				return nil, err
			}
			result.Created++
			continue
		}

		var userID *int64
		if user != nil {
			userID = &user.ID
		}
		membership := models.OrganizationMembership{
			BenefitProgramID: program.ID,
			OrganizationID:   organization.ID,
			UserID:           userID,
			Email:            row.Email,
			Status:           models.MembershipPending,
		}
		if err := model.Create(ctx, &membership); err != nil {
			return nil, err
		}

		link, recipient, err := importInvitationLink(ctx, organization, program, row, actor, user)
		if err != nil {
			return nil, err
		}
		if err := mail.To(recipient).Queue(ctx, mails.OrganizationInvitation{
			Name:             row.Name,
			OrganizationName: organization.TradeName,
			URL:              link,
			ExpiresAt:        now.Add(7 * 24 * time.Hour),
		}); err != nil {
			return nil, err
		}

		result.Created++
		result.InvitationsSent++
	}

	if err := ForgetPreview(ctx, organization.ID, token); err != nil {
		return nil, err
	}

	if err := tenancy.Write(ctx, &actor.ID, "beneficiary.imported", "organization", organization.ID, map[string]any{
		"created": result.Created,
		"skipped": result.Skipped,
		"invalid": result.Invalid,
	}, ip); err != nil {
		return nil, err
	}

	return result, nil
}

type DeactivateResult struct {
	Deactivated int      `json:"deactivated"`
	Missing     []string `json:"missing"`
}

// BulkDeactivate desactiva membresías por correo dentro de la institución.
func BulkDeactivate(ctx context.Context, organization *models.Organization, emails []string, actor *models.User, ip string) (*DeactivateResult, error) {
	now := date.Now(ctx)
	result := &DeactivateResult{Missing: []string{}}

	for _, email := range emails {
		membership, err := findMembership(ctx, organization.ID, email)
		if err != nil {
			return nil, err
		}
		if membership == nil {
			result.Missing = append(result.Missing, email)
			continue
		}
		if membership.Status == models.MembershipDeactivated {
			continue
		}

		if err := model.Update(ctx, membership, db.Values{
			"status":         models.MembershipDeactivated,
			"deactivated_at": now,
		}); err != nil {
			return nil, err
		}
		result.Deactivated++
	}

	if err := tenancy.Write(ctx, &actor.ID, "beneficiary.bulk_deactivated", "organization", organization.ID, map[string]any{
		"deactivated": result.Deactivated,
	}, ip); err != nil {
		return nil, err
	}

	return result, nil
}

func importInvitationLink(ctx context.Context, organization *models.Organization, program *models.BenefitProgram, row PreviewRow, actor *models.User, user *models.User) (string, mail.Address, error) {
	if user != nil {
		return config.From(ctx).App.URL + "/login", mail.Address{Name: user.Name, Email: user.Email}, nil
	}

	invitation := models.Invitation{
		OrganizationID:   organization.ID,
		BenefitProgramID: program.ID,
		Email:            row.Email,
		Token:            str.Random(48),
		InvitedBy:        actor.ID,
		ExpiresAt:        date.Now(ctx).Add(7 * 24 * time.Hour),
	}
	if err := model.Create(ctx, &invitation); err != nil {
		return "", mail.Address{}, err
	}

	link, err := urls.Route(ctx, "register.invitation", "token", invitation.Token)
	if err != nil {
		return "", mail.Address{}, err
	}

	return link, mail.Address{Name: row.Name, Email: row.Email}, nil
}
