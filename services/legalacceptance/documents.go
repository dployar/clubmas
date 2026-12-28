package legalacceptance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrDocumentNotFound     = errors.New("documento legal no disponible")
	ErrDocumentIntegrity    = errors.New("integridad del documento legal verificada con fallo")
	ErrHashMismatch         = errors.New("el hash presentado no coincide con la versión vigente")
	ErrInvalidEvent         = errors.New("tipo de evento no válido")
	ErrRepresentation       = errors.New("capacidad de representación no verificada")
	ErrTenantMismatch       = errors.New("el contexto institucional no coincide")
	ErrConsentNotRequired   = errors.New("esta finalidad no requiere consentimiento según la base jurídica aplicable")
	ErrConsentNotFound      = errors.New("consentimiento activo no encontrado")
	ErrIdempotencyConflict  = errors.New("la clave de idempotencia ya fue usada con otros datos")
	ErrConsentNotActive     = errors.New("el consentimiento ya fue retirado")
	ErrContractualDuplicate = errors.New("esta versión ya fue aceptada contractualmente para este actor y tenant")
)

// SHA256Text devuelve el hash hexadecimal del contenido exacto presentado.
func SHA256Text(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// Current devuelve la versión aprobada y vigente de un documento, verificando
// que el snapshot presented_text coincida con su SHA-256 registrado.
func Current(ctx context.Context, documentID string, at time.Time) (*models.LegalDocumentVersion, error) {
	versions, err := model.Query[models.LegalDocumentVersion]().
		WhereEq("document_id", documentID).
		WhereEq("approved", true).
		OrderByDesc("effective_from").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for i := range versions {
		version := &versions[i]
		if !version.IsEffective(at) {
			continue
		}
		if SHA256Text(version.PresentedText) != version.SHA256 {
			return nil, fmt.Errorf("%w: %s/%s", ErrDocumentIntegrity, documentID, version.Version)
		}
		return version, nil
	}
	return nil, ErrDocumentNotFound
}

// ByID recupera una versión por identificador verificando la integridad del snapshot.
func ByID(ctx context.Context, id int64) (*models.LegalDocumentVersion, error) {
	var version models.LegalDocumentVersion
	version, err := model.Query[models.LegalDocumentVersion]().Find(ctx, id)
	if err != nil {
		return nil, err
	}
	if SHA256Text(version.PresentedText) != version.SHA256 {
		return nil, fmt.Errorf("%w: version_id=%d", ErrDocumentIntegrity, id)
	}
	return &version, nil
}

// HasContractualAcceptance indica si ya existe aceptación contractual activa
// para la combinación de versión, actor y tenant.
func HasContractualAcceptance(ctx context.Context, eventType string, versionID, actorID, orgID, merchantID int64) (bool, error) {
	query := model.Query[models.LegalAcceptanceEvent]().
		WhereEq("event_type", eventType).
		WhereEq("document_version_id", versionID).
		WhereEq("actor_user_id", actorID)
	if orgID > 0 {
		query = query.WhereEq("organization_id", orgID)
	} else {
		query = query.WhereNull("organization_id")
	}
	if merchantID > 0 {
		query = query.WhereEq("merchant_id", merchantID)
	} else {
		query = query.WhereNull("merchant_id")
	}
	count, err := query.Count(ctx)
	return count > 0, err
}

// EnsureAvailable exige base de datos operativa antes de escribir eventos.
func EnsureAvailable(ctx context.Context) error {
	if _, err := db.SelectOne[int64](ctx, "SELECT 1"); err != nil {
		return err
	}
	return nil
}
