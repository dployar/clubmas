package legalacceptance

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// RetentionPolicy define la conservación sin fijar plazos jurídicos no aprobados.
// RetentionDays == 0 desactiva la eliminación/anonimización automática.
type RetentionPolicy struct {
	RetentionDays int
	Apply         bool
}

var ErrRetentionDisabled = errors.New("la política de retención no autoriza eliminación automática")

// ApplyAnonymization anonimiza campos personales conservando documento, versión,
// hash, tipo, timestamp y cadena de integridad. Requiere política explícita y
// habilita el mantenimiento solo dentro de la transacción.
func ApplyAnonymization(ctx context.Context, policy RetentionPolicy, adminID int64, ip string) (int, error) {
	if !policy.Apply || policy.RetentionDays <= 0 {
		return 0, ErrRetentionDisabled
	}
	cutoff := date.Now(ctx).AddDate(0, 0, -policy.RetentionDays)
	candidates, err := model.Query[models.LegalAcceptanceEvent]().
		WhereLt("occurred_at", cutoff).
		WhereNull("anonymized_at").
		Get(ctx)
	if err != nil {
		return 0, err
	}

	processed := 0
	err = db.Transaction(ctx, func(tx context.Context) error {
		if _, err := db.Exec(tx, "SET LOCAL legal.acceptance.maintenance = 'on'"); err != nil {
			return err
		}
		for i := range candidates {
			event := &candidates[i]
			if err := model.Update(tx, event, db.Values{
				"actor_user_id":   nil,
				"anonymous_ref":   nil,
				"ip_truncated":    nil,
				"ua_family":       nil,
				"anonymized_at":   date.Now(tx),
				"retention_until": (*time.Time)(nil),
			}); err != nil {
				return err
			}
			processed++
		}
		if processed > 0 {
			return AuditWrite(tx, &adminID, "legal.evidence.anonymized", "legal_acceptance_event", 0,
				map[string]any{"count": processed, "policy_days": policy.RetentionDays}, TruncateIPValue(ip))
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return processed, nil
}
