package representation

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/tenancy"
)

var (
	ErrForbidden         = errors.New("solo administración de plataforma puede gestionar representación contractual")
	ErrSelfAuthorization = errors.New("no se permite la autoasignación de representación contractual")
	ErrInvalidInput      = errors.New("datos de representación contractual inválidos")
	ErrAlreadyActive     = errors.New("ya existe una representación activa para ese alcance")
	ErrNotFound          = errors.New("representación contractual no encontrada")
)

type GrantInput struct {
	UserID         int64
	OrganizationID *int64
	MerchantID     *int64
	Scope          string
	Reason         string
	GrantedAt      time.Time
}

// Grant registra una autorización explícita. Solo un superadministrador puede
// otorgarla y no puede autoasignársela.
func Grant(ctx context.Context, input GrantInput, actor *models.User, ip string) (*models.ContractualRepresentation, error) {
	if actor == nil || !actor.IsSuperadmin {
		return nil, ErrForbidden
	}
	if input.UserID <= 0 || actor.ID == input.UserID {
		return nil, ErrSelfAuthorization
	}
	if (input.OrganizationID == nil) == (input.MerchantID == nil) {
		return nil, ErrInvalidInput
	}
	scope := strings.TrimSpace(input.Scope)
	if scope == "" {
		scope = "contractual"
	}
	if len(scope) > 80 {
		return nil, ErrInvalidInput
	}
	var created *models.ContractualRepresentation
	err := db.Transaction(ctx, func(tx context.Context) error {
		if _, err := model.Query[models.User]().Find(tx, input.UserID); err != nil {
			if db.IsNotFound(err) {
				return ErrInvalidInput
			}
			return err
		}
		if input.OrganizationID != nil {
			if _, err := model.Query[models.Organization]().Find(tx, *input.OrganizationID); err != nil {
				if db.IsNotFound(err) {
					return ErrInvalidInput
				}
				return err
			}
		}
		if input.MerchantID != nil {
			if _, err := model.Query[models.Merchant]().Find(tx, *input.MerchantID); err != nil {
				if db.IsNotFound(err) {
					return ErrInvalidInput
				}
				return err
			}
		}
		if existing, err := findActive(tx, input.UserID, input.OrganizationID, input.MerchantID, scope); err == nil {
			created = existing
			return ErrAlreadyActive
		} else if !errors.Is(err, ErrNotFound) {
			return err
		}
		at := input.GrantedAt
		if at.IsZero() {
			at = time.Now().UTC()
		}
		reason := strings.TrimSpace(input.Reason)
		row := models.ContractualRepresentation{
			UserID:         input.UserID,
			OrganizationID: input.OrganizationID,
			MerchantID:     input.MerchantID,
			Scope:          scope,
			GrantedBy:      actor.ID,
			GrantedAt:      at,
			Reason:         optional(reason),
		}
		if err := model.Create(tx, &row); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrAlreadyActive
			}
			return err
		}
		created = &row
		return tenancy.Write(tx, &actor.ID, "representation.granted", "contractual_representation", row.ID, map[string]any{
			"user_id":         row.UserID,
			"organization_id": row.OrganizationID,
			"merchant_id":     row.MerchantID,
			"scope":           row.Scope,
		}, ip)
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// Revoke revoca una autorización activa conservando el historial.
func Revoke(ctx context.Context, representationID int64, actor *models.User, reason string, at time.Time, ip string) (*models.ContractualRepresentation, error) {
	if actor == nil || !actor.IsSuperadmin {
		return nil, ErrForbidden
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	var revoked *models.ContractualRepresentation
	err := db.Transaction(ctx, func(tx context.Context) error {
		row, err := model.Query[models.ContractualRepresentation]().WhereEq("id", representationID).LockForUpdate().First(tx)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if row.RevokedAt != nil {
			revoked = &row
			return nil
		}
		reasonPtr := optional(strings.TrimSpace(reason))
		if err := model.Update(tx, &row, db.Values{
			"revoked_by":        actor.ID,
			"revoked_at":        at,
			"revocation_reason": reasonPtr,
		}); err != nil {
			return err
		}
		revoked = &row
		return tenancy.Write(tx, &actor.ID, "representation.revoked", "contractual_representation", row.ID, map[string]any{
			"user_id":         row.UserID,
			"organization_id": row.OrganizationID,
			"merchant_id":     row.MerchantID,
			"scope":           row.Scope,
		}, ip)
	})
	if err != nil {
		return nil, err
	}
	return revoked, nil
}

// HasActive indica si el usuario tiene representación vigente para el tenant,
// el alcance del evento y el instante dado. La revocación no altera el pasado.
func HasActive(ctx context.Context, userID int64, organizationID, merchantID *int64, eventType string, at time.Time) (bool, error) {
	query := model.Query[models.ContractualRepresentation]().
		WhereEq("user_id", userID).
		WhereNull("revoked_at").
		WhereLe("granted_at", at).
		WhereIn("scope", []string{"contractual", eventType})
	if organizationID != nil {
		query = query.WhereEq("organization_id", *organizationID)
	} else if merchantID != nil {
		query = query.WhereEq("merchant_id", *merchantID)
	} else {
		return false, nil
	}
	count, err := query.Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func findActive(ctx context.Context, userID int64, organizationID, merchantID *int64, scope string) (*models.ContractualRepresentation, error) {
	query := model.Query[models.ContractualRepresentation]().
		WhereEq("user_id", userID).
		WhereEq("scope", scope).
		WhereNull("revoked_at")
	if organizationID != nil {
		query = query.WhereEq("organization_id", *organizationID)
	} else if merchantID != nil {
		query = query.WhereEq("merchant_id", *merchantID)
	}
	row, err := query.First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
