package memberships

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

type PreviewRow struct {
	Line   int      `json:"line"`
	Email  string   `json:"email"`
	Name   string   `json:"name"`
	Phone  string   `json:"phone"`
	Errors []string `json:"errors"`
	Valid  bool     `json:"valid"`
}

type Preview struct {
	Token          string       `json:"token"`
	OrganizationID int64        `json:"organization_id"`
	UserID         int64        `json:"user_id"`
	FileErrors     []string     `json:"file_errors"`
	Rows           []PreviewRow `json:"rows"`
	ValidRows      int          `json:"valid_rows"`
	InvalidRows    int          `json:"invalid_rows"`
	CreatedAt      time.Time    `json:"created_at"`
}

// BuildPreview valida cada fila y guarda la vista previa asociada a la institución.
func BuildPreview(ctx context.Context, organization *models.Organization, user *models.User, rows []ImportRow) (*Preview, error) {
	now := date.Now(ctx)

	memberships, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organization.ID).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	existingMembers := map[string]bool{}
	for _, membership := range memberships {
		existingMembers[strings.ToLower(membership.Email)] = true
	}

	invitations, err := model.Query[models.Invitation]().
		WhereEq("organization_id", organization.ID).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	pendingInvitations := map[string]bool{}
	for _, invitation := range invitations {
		if invitation.IsPending(now) {
			pendingInvitations[strings.ToLower(invitation.Email)] = true
		}
	}

	preview := &Preview{
		Token:          str.Random(40),
		OrganizationID: organization.ID,
		UserID:         user.ID,
		Rows:           make([]PreviewRow, 0, len(rows)),
		CreatedAt:      now,
	}

	seen := map[string]bool{}
	for _, row := range rows {
		errors := []string{}
		email := strings.ToLower(strings.TrimSpace(row.Email))

		switch {
		case email == "":
			errors = append(errors, "missing_email")
		case !validEmail(email):
			errors = append(errors, "invalid_email")
		}
		if strings.TrimSpace(row.Name) == "" {
			errors = append(errors, "missing_name")
		}
		if email != "" {
			if seen[email] {
				errors = append(errors, "duplicate_in_file")
			}
			seen[email] = true

			if existingMembers[email] || pendingInvitations[email] {
				errors = append(errors, "duplicate_in_organization")
			}
		}

		item := PreviewRow{
			Line:   row.Line,
			Email:  email,
			Name:   strings.TrimSpace(row.Name),
			Phone:  strings.TrimSpace(row.Phone),
			Errors: errors,
			Valid:  len(errors) == 0,
		}
		if item.Valid {
			preview.ValidRows++
		} else {
			preview.InvalidRows++
		}
		preview.Rows = append(preview.Rows, item)
	}

	if err := cache.From(ctx).Put(ctx, previewKey(organization.ID, preview.Token), preview, time.Hour); err != nil {
		return nil, err
	}

	return preview, nil
}

// LoadPreview recupera una vista previa de la misma institución.
func LoadPreview(ctx context.Context, organizationID int64, token string) (*Preview, error) {
	preview, ok, err := cache.From(ctx).Get[*Preview](ctx, previewKey(organizationID, token))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrPreviewNotFound
	}

	return preview, nil
}

func ForgetPreview(ctx context.Context, organizationID int64, token string) error {
	return cache.From(ctx).Forget(ctx, previewKey(organizationID, token))
}

func previewKey(organizationID int64, token string) string {
	return fmt.Sprintf("beneficiary-import:%d:%s", organizationID, token)
}

func validEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && strings.EqualFold(address.Address, value)
}
