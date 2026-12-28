package legalacceptance

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// RecordInput describe una solicitud de aceptación o consentimiento. El tenant
// y el rol se derivan siempre del contexto autenticado, nunca del cliente.
type RecordInput struct {
	DocumentID          string
	Version             string
	EventType           string
	PresentedTextSHA256 string
	ActorUserID         *int64
	AnonymousRef        *string
	OrganizationID      *int64
	MerchantID          *int64
	RoleAtEvent         *string
	Representation      string
	ConsentScope        *string
	AcceptanceMethod    string
	IdempotencyKey      *string
	IP                  string
	UserAgent           string
	RetentionUntil      *time.Time
}

// ConsentBasisRequired define, por política configurable, si un consentimiento
// es la base jurídica aplicable. No fija obligaciones legales definitivas.
var ConsentBasisRequired = map[string]bool{
	models.ConsentMarketing: true,
	models.ConsentCookies:   true,
}

func isContractual(eventType string) bool {
	for _, t := range models.ContractualEvents {
		if t == eventType {
			return true
		}
	}
	return false
}

func isConsent(eventType string) bool {
	for _, t := range models.ConsentEvents {
		if t == eventType {
			return true
		}
	}
	return false
}

// Record registra un evento verificable con idempotencia por solicitud,
// sin impedir ciclos legítimos de consentimiento ni reaceptaciones.
func Record(ctx context.Context, in RecordInput) (*models.LegalAcceptanceEvent, bool, error) {
	if err := EnsureAvailable(ctx); err != nil {
		return nil, false, err
	}
	if !validEventType(in.EventType) {
		return nil, false, ErrInvalidEvent
	}
	if in.ActorUserID == nil && (in.AnonymousRef == nil || strings.TrimSpace(*in.AnonymousRef) == "") {
		return nil, false, errors.New("se requiere actor autenticado o referencia anónima")
	}

	orgID := int64Value(in.OrganizationID)
	merchantID := int64Value(in.MerchantID)
	actorID := int64Value(in.ActorUserID)

	// Idempotencia de solicitud: devuelve el evento previo solo si la solicitud
	// coincide en actor, tenant, documento y prestación; nunca filtra evidencia
	// de otro actor ante una clave repetida.
	if in.IdempotencyKey != nil && strings.TrimSpace(*in.IdempotencyKey) != "" {
		existing, err := findByIdempotencyKey(ctx, *in.IdempotencyKey)
		if err != nil {
			return nil, false, err
		}
		if existing != nil {
			return replayRecord(ctx, existing, in)
		}
	}

	now := date.Now(ctx)
	version, err := Current(ctx, in.DocumentID, now)
	if err != nil {
		return nil, false, err
	}
	if in.Version != "" && in.Version != version.Version {
		return nil, false, ErrHashMismatch
	}
	if in.PresentedTextSHA256 != version.SHA256 {
		return nil, false, ErrHashMismatch
	}

	if isContractual(in.EventType) {
		if orgID == 0 && merchantID == 0 {
			return nil, false, ErrTenantMismatch
		}
		if in.Representation != models.CapacityAuthorizedRepresentative {
			return nil, false, ErrRepresentation
		}
		exists, err := HasContractualAcceptance(ctx, in.EventType, version.ID, actorID, orgID, merchantID)
		if err != nil {
			return nil, false, err
		}
		if exists {
			if in.IdempotencyKey != nil && strings.TrimSpace(*in.IdempotencyKey) != "" {
				if existing, findErr := findByIdempotencyKey(ctx, *in.IdempotencyKey); findErr == nil && existing != nil {
					return replayRecord(ctx, existing, in)
				}
			}
			return nil, false, ErrContractualDuplicate
		}
	}

	if isConsent(in.EventType) {
		scope := consentScope(in)
		if scope == models.ConsentCookies || scope == models.ConsentMarketing {
			if !ConsentBasisRequired[scope] {
				return nil, false, ErrConsentNotRequired
			}
		}
	}

	previous, err := LastChainHash(ctx, orgID, merchantID)
	if err != nil {
		return nil, false, err
	}
	nowMicro := now.UTC().Truncate(time.Microsecond)
	occurred := nowMicro.Format(time.RFC3339Nano)
	scopePtr := in.ConsentScope
	if isConsent(in.EventType) {
		computed := consentScope(in)
		scopePtr = &computed
	}
	scope := ""
	if scopePtr != nil {
		scope = *scopePtr
	}
	key := ""
	if in.IdempotencyKey != nil {
		key = *in.IdempotencyKey
	}
	hash := ChainHash(previous, in.EventType, version.ID, orgID, merchantID, version.SHA256, scope, key, occurred)
	supersedesID, err := priorContractualEventID(ctx, in.EventType, actorID, orgID, merchantID)
	if err != nil {
		return nil, false, err
	}

	method := in.AcceptanceMethod
	if method == "" {
		method = models.MethodExplicitCheckbox
	}
	event := models.LegalAcceptanceEvent{
		EventType:              in.EventType,
		DocumentVersionID:      version.ID,
		ActorUserID:            in.ActorUserID,
		AnonymousRef:           in.AnonymousRef,
		OrganizationID:         in.OrganizationID,
		MerchantID:             in.MerchantID,
		RoleAtEvent:            in.RoleAtEvent,
		RepresentationCapacity: strPtrOrNil(in.Representation),
		OccurredAt:             nowMicro,
		PresentedTextSHA256:    version.SHA256,
		IdempotencyKey:         in.IdempotencyKey,
		ConsentScope:           scopePtr,
		AcceptanceMethod:       method,
		EvidenceRef:            fmt.Sprintf("legal:%d:%s", version.ID, hash[:16]),
		SupersedesID:           supersedesID,
		IPTruncated:            TruncateIP(in.IP),
		UAFamily:               UAFamily(in.UserAgent),
		IntegrityHash:          hash,
		RetentionUntil:         in.RetentionUntil,
	}

	var created *models.LegalAcceptanceEvent
	err = db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Create(tx, &event); err != nil {
			return err
		}
		created = &event
		details := map[string]any{
			"event_type":       event.EventType,
			"document_version": version.ID,
			"sha256":           version.SHA256,
			"integrity_hash":   event.IntegrityHash,
		}
		return AuditWrite(tx, in.ActorUserID, "legal.acceptance.recorded", "legal_acceptance_event", event.ID, details, TruncateIPValue(in.IP))
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			if in.IdempotencyKey != nil {
				existing, findErr := findByIdempotencyKey(ctx, *in.IdempotencyKey)
				if findErr == nil && existing != nil {
					return replayRecord(ctx, existing, in)
				}
			}
			if isContractual(in.EventType) {
				exists, findErr := HasContractualAcceptance(ctx, in.EventType, version.ID, actorID, orgID, merchantID)
				if findErr == nil && exists {
					return nil, false, ErrContractualDuplicate
				}
			}
		}
		return nil, false, err
	}
	return created, false, nil
}

// replayRecord valida que la clave de idempotencia corresponda exactamente a
// la misma solicitud. Cualquier diferencia es conflicto, no un replay válido.
func replayRecord(ctx context.Context, existing *models.LegalAcceptanceEvent, in RecordInput) (*models.LegalAcceptanceEvent, bool, error) {
	if existing.EventType != in.EventType ||
		!sameInt64(existing.ActorUserID, in.ActorUserID) ||
		!sameInt64(existing.OrganizationID, in.OrganizationID) ||
		!sameInt64(existing.MerchantID, in.MerchantID) ||
		existing.PresentedTextSHA256 != in.PresentedTextSHA256 {
		return nil, false, ErrIdempotencyConflict
	}
	if !sameString(existing.AnonymousRef, in.AnonymousRef) {
		return nil, false, ErrIdempotencyConflict
	}
	expectedScope := in.ConsentScope
	if isConsent(in.EventType) {
		computed := consentScope(in)
		expectedScope = &computed
	}
	if !sameString(existing.ConsentScope, expectedScope) {
		return nil, false, ErrIdempotencyConflict
	}
	version, err := model.Query[models.LegalDocumentVersion]().Find(ctx, existing.DocumentVersionID)
	if err != nil {
		return nil, false, ErrIdempotencyConflict
	}
	if version.DocumentID != in.DocumentID || (in.Version != "" && version.Version != in.Version) || version.SHA256 != in.PresentedTextSHA256 {
		return nil, false, ErrIdempotencyConflict
	}
	return existing, true, nil
}

func sameInt64(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sameString(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// EffectiveConsent reconstruye el estado efectivo de un consentimiento desde
// su historial ordenado, permitiendo múltiples ciclos otorgar/retirar/otorgar.
func EffectiveConsent(ctx context.Context, scope string, actorID, orgID, merchantID int64) (bool, *models.LegalAcceptanceEvent, error) {
	query := model.Query[models.LegalAcceptanceEvent]().
		WhereEq("consent_scope", scope).
		OrderByDesc("occurred_at").
		OrderByDesc("id")
	if actorID > 0 {
		query = query.WhereEq("actor_user_id", actorID)
	} else {
		query = query.WhereNull("actor_user_id")
	}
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
	events, err := query.Get(ctx)
	if err != nil {
		return false, nil, err
	}
	for i := range events {
		switch events[i].EventType {
		case models.EventConsentWithdrawal:
			return false, &events[i], nil
		case models.EventMarketingConsent, models.EventCookieConsent, models.EventSpecificProcessingConsent:
			return true, &events[i], nil
		}
	}
	return false, nil, nil
}

func findByIdempotencyKey(ctx context.Context, key string) (*models.LegalAcceptanceEvent, error) {
	found, err := model.Query[models.LegalAcceptanceEvent]().WhereEq("idempotency_key", key).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &found, nil
}

func validEventType(t string) bool {
	all := append(append([]string{}, models.ContractualEvents...),
		models.EventPrivacyNotice, models.EventConsentWithdrawal)
	all = append(all, models.ConsentEvents...)
	for _, candidate := range all {
		if candidate == t {
			return true
		}
	}
	return false
}

func consentScope(in RecordInput) string {
	if in.ConsentScope != nil && strings.TrimSpace(*in.ConsentScope) != "" {
		return *in.ConsentScope
	}
	switch in.EventType {
	case models.EventMarketingConsent:
		return models.ConsentMarketing
	case models.EventCookieConsent:
		return models.ConsentCookies
	default:
		return ""
	}
}

func int64Value(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func strPtrOrNil(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

// TruncateIPValue expone la IP truncada para auditoría sin datos personales completos.
func TruncateIPValue(raw string) string {
	if v := TruncateIP(raw); v != nil {
		return *v
	}
	return ""
}

// priorContractualEventID vincula una reaceptación con la aceptación
// contractual anterior del mismo actor y tenant.
func priorContractualEventID(ctx context.Context, eventType string, actorID, orgID, merchantID int64) (*int64, error) {
	if eventType != models.EventContractualReacceptance {
		return nil, nil
	}
	query := model.Query[models.LegalAcceptanceEvent]().
		WhereIn("event_type", []string{models.EventContractualTerms, models.EventSubscriptionContract, models.EventMerchantAgreement, models.EventContractualReacceptance}).
		OrderByDesc("id")
	if actorID > 0 {
		query = query.WhereEq("actor_user_id", actorID)
	} else {
		query = query.WhereNull("actor_user_id")
	}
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
	previous, err := query.First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &previous.ID, nil
}
