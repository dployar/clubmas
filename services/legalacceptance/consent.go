package legalacceptance

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// WithdrawInput identifica el consentimiento a retirar.
type WithdrawInput struct {
	ConsentEventID int64
	ActorUserID    *int64
	OrganizationID *int64
	MerchantID     *int64
	IdempotencyKey *string
	IP             string
	UserAgent      string
	RetentionUntil *time.Time
}

// Withdraw registra un evento de retiro vinculado al consentimiento original,
// sin alterar ni eliminar el historial previo.
func Withdraw(ctx context.Context, in WithdrawInput) (*models.LegalAcceptanceEvent, bool, error) {
	if in.IdempotencyKey != nil && strings.TrimSpace(*in.IdempotencyKey) != "" {
		existing, err := findByIdempotencyKey(ctx, *in.IdempotencyKey)
		if err != nil {
			return nil, false, err
		}
		if existing != nil {
			return replayWithdraw(existing, in)
		}
	}

	consent, err := model.Query[models.LegalAcceptanceEvent]().Find(ctx, in.ConsentEventID)
	if db.IsNotFound(err) {
		return nil, false, ErrConsentNotFound
	}
	if err != nil {
		return nil, false, err
	}
	if in.ActorUserID != nil && (consent.ActorUserID == nil || *consent.ActorUserID != *in.ActorUserID) {
		return nil, false, ErrTenantMismatch
	}
	if in.OrganizationID != nil && (consent.OrganizationID == nil || *consent.OrganizationID != *in.OrganizationID) {
		return nil, false, ErrTenantMismatch
	}
	if in.MerchantID != nil && (consent.MerchantID == nil || *consent.MerchantID != *in.MerchantID) {
		return nil, false, ErrTenantMismatch
	}
	if !isConsent(consent.EventType) {
		return nil, false, ErrInvalidEvent
	}

	active, _, err := EffectiveConsent(ctx, valueOf(consent.ConsentScope),
		int64Value(in.ActorUserID), int64Value(in.OrganizationID), int64Value(in.MerchantID))
	if err != nil {
		return nil, false, err
	}
	if !active {
		return nil, false, ErrConsentNotActive
	}

	nowMicro := date.Now(ctx).UTC().Truncate(time.Microsecond)
	orgID := int64Value(in.OrganizationID)
	merchantID := int64Value(in.MerchantID)
	previous, err := LastChainHash(ctx, orgID, merchantID)
	if err != nil {
		return nil, false, err
	}
	occurred := nowMicro.Format(time.RFC3339Nano)
	key := ""
	if in.IdempotencyKey != nil {
		key = *in.IdempotencyKey
	}
	hash := ChainHash(previous, models.EventConsentWithdrawal, consent.DocumentVersionID,
		orgID, merchantID, consent.PresentedTextSHA256, valueOf(consent.ConsentScope), key, occurred)

	event := models.LegalAcceptanceEvent{
		EventType:           models.EventConsentWithdrawal,
		DocumentVersionID:   consent.DocumentVersionID,
		ActorUserID:         in.ActorUserID,
		AnonymousRef:        consent.AnonymousRef,
		OrganizationID:      in.OrganizationID,
		MerchantID:          in.MerchantID,
		RoleAtEvent:         consent.RoleAtEvent,
		OccurredAt:          nowMicro,
		PresentedTextSHA256: consent.PresentedTextSHA256,
		IdempotencyKey:      in.IdempotencyKey,
		ConsentScope:        consent.ConsentScope,
		AcceptanceMethod:    models.MethodWithdrawalAction,
		EvidenceRef:         fmtRef(consent.DocumentVersionID, hash),
		SupersedesID:        &consent.ID,
		IPTruncated:         TruncateIP(in.IP),
		UAFamily:            UAFamily(in.UserAgent),
		IntegrityHash:       hash,
		RetentionUntil:      in.RetentionUntil,
	}

	var created *models.LegalAcceptanceEvent
	err = db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Create(tx, &event); err != nil {
			return err
		}
		created = &event
		return AuditWrite(tx, in.ActorUserID, "legal.consent.withdrawn", "legal_acceptance_event", event.ID,
			map[string]any{"supersedes_id": consent.ID, "scope": valueOf(consent.ConsentScope)}, TruncateIPValue(in.IP))
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			if in.IdempotencyKey != nil {
				existing, findErr := findByIdempotencyKey(ctx, *in.IdempotencyKey)
				if findErr == nil && existing != nil {
					return replayWithdraw(existing, in)
				}
			}
			existing, findErr := model.Query[models.LegalAcceptanceEvent]().
				WhereEq("event_type", models.EventConsentWithdrawal).
				WhereEq("supersedes_id", consent.ID).
				OrderByDesc("id").
				First(ctx)
			if findErr == nil && sameInt64(existing.ActorUserID, in.ActorUserID) {
				return &existing, true, nil
			}
		}
		return nil, false, err
	}
	return created, false, nil
}

func replayWithdraw(existing *models.LegalAcceptanceEvent, in WithdrawInput) (*models.LegalAcceptanceEvent, bool, error) {
	if existing.EventType != models.EventConsentWithdrawal ||
		existing.SupersedesID == nil || *existing.SupersedesID != in.ConsentEventID ||
		!sameInt64(existing.ActorUserID, in.ActorUserID) ||
		!sameInt64(existing.OrganizationID, in.OrganizationID) ||
		!sameInt64(existing.MerchantID, in.MerchantID) {
		return nil, false, ErrIdempotencyConflict
	}
	return existing, true, nil
}

func valueOf(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func fmtRef(versionID int64, hash string) string {
	return fmt.Sprintf("legal:%s:%s", strconv.FormatInt(versionID, 10), hash[:16])
}
