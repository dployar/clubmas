package legalacceptance

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrExportUnauthorized = errors.New("exportación no autorizada")
	ErrExportUnavailable  = errors.New("descarga no disponible o expirada")
	ErrChainBroken        = errors.New("cadena de integridad de eventos verificada con fallo")
)

// ExportFilter acota la generación a un único tenant.
type ExportFilter struct {
	OrganizationID *int64
	MerchantID     *int64
	From           *time.Time
	To             *time.Time
	DocumentID     *string
	EventType      *string
}

// GenerateExport crea un registro persistente y auditable, y devuelve el token
// de descarga de un solo uso. No expone URLs públicas ni evidencia de otros tenants.
func GenerateExport(ctx context.Context, adminID int64, filter ExportFilter, ip string) (*models.EvidenceExport, error) {
	if adminID <= 0 {
		return nil, ErrExportUnauthorized
	}
	orgID := int64Value(filter.OrganizationID)
	merchantID := int64Value(filter.MerchantID)
	if orgID == 0 && merchantID == 0 {
		return nil, ErrExportUnauthorized
	}
	if orgID > 0 && merchantID > 0 {
		return nil, ErrExportUnauthorized
	}

	events, err := queryEvents(ctx, filter)
	if err != nil {
		return nil, err
	}
	if err := VerifyChain(ctx, events); err != nil {
		return nil, err
	}

	payload, err := json.Marshal(struct {
		OrganizationID *int64                        `json:"organization_id,omitempty"`
		MerchantID     *int64                        `json:"merchant_id,omitempty"`
		Events         []models.LegalAcceptanceEvent `json:"events"`
	}{filter.OrganizationID, filter.MerchantID, events})
	if err != nil {
		return nil, err
	}

	tokenBytes := make([]byte, 24)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, err
	}

	filters, err := json.Marshal(filter)
	if err != nil {
		return nil, err
	}
	var filtersJSON models.JSON
	if err := json.Unmarshal(filters, &filtersJSON); err != nil {
		return nil, err
	}

	export := models.EvidenceExport{
		RequestedBy:    adminID,
		OrganizationID: filter.OrganizationID,
		MerchantID:     filter.MerchantID,
		Filters:        filtersJSON,
		SHA256:         SHA256Text(string(payload)),
		RowCount:       len(events),
		DownloadToken:  hex.EncodeToString(tokenBytes),
		ExpiresAt:      date.Now(ctx).Add(15 * time.Minute),
	}
	payloadSHA := export.SHA256

	var created *models.EvidenceExport
	err = db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Create(tx, &export); err != nil {
			return err
		}
		created = &export
		return AuditWrite(tx, &adminID, "legal.evidence.exported", "evidence_export", export.ID,
			map[string]any{
				"organization_id": orgID,
				"merchant_id":     merchantID,
				"sha256":          payloadSHA,
				"row_count":       export.RowCount,
			}, TruncateIPValue(ip))
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// DownloadPayload valida autorización, token y vigencia, consume el token de
// un solo uso y devuelve el archivo junto con su SHA-256.
func DownloadPayload(ctx context.Context, exportID, adminID int64, token string) ([]byte, string, error) {
	if adminID <= 0 || token == "" {
		return nil, "", ErrExportUnauthorized
	}
	export, err := model.Query[models.EvidenceExport]().Find(ctx, exportID)
	if db.IsNotFound(err) {
		return nil, "", ErrExportUnavailable
	}
	if err != nil {
		return nil, "", err
	}
	if export.RequestedBy != adminID || export.DownloadToken != token || export.DownloadedAt != nil {
		return nil, "", ErrExportUnauthorized
	}
	if date.Now(ctx).After(export.ExpiresAt) {
		return nil, "", ErrExportUnavailable
	}

	events, err := queryEvents(ctx, ExportFilter{
		OrganizationID: export.OrganizationID,
		MerchantID:     export.MerchantID,
	})
	if err != nil {
		return nil, "", err
	}
	payload, err := json.Marshal(struct {
		OrganizationID *int64                        `json:"organization_id,omitempty"`
		MerchantID     *int64                        `json:"merchant_id,omitempty"`
		Events         []models.LegalAcceptanceEvent `json:"events"`
	}{export.OrganizationID, export.MerchantID, events})
	if err != nil {
		return nil, "", err
	}
	if SHA256Text(string(payload)) != export.SHA256 {
		return nil, "", ErrChainBroken
	}

	now := date.Now(ctx)
	if err := model.Update(ctx, &export, db.Values{"downloaded_at": now}); err != nil {
		return nil, "", err
	}
	return payload, export.SHA256, nil
}

// VerifyChain comprueba el snapshot presentado y el encadenamiento por actor
// y tenant. Cada actor mantiene su propia cadena iniciada en "genesis".
func VerifyChain(ctx context.Context, events []models.LegalAcceptanceEvent) error {
	versions, err := model.Query[models.LegalDocumentVersion]().Get(ctx)
	if err != nil {
		return err
	}
	byID := make(map[int64]models.LegalDocumentVersion, len(versions))
	for _, v := range versions {
		byID[v.ID] = v
	}
	previous := map[string]string{}
	for _, event := range events {
		version, ok := byID[event.DocumentVersionID]
		if !ok || SHA256Text(version.PresentedText) != version.SHA256 || version.SHA256 != event.PresentedTextSHA256 {
			return ErrChainBroken
		}
		chainKey := fmt.Sprintf("%d|%d|%d", int64Value(event.ActorUserID), int64Value(event.OrganizationID), int64Value(event.MerchantID))
		prev := previous[chainKey]
		if prev == "" {
			prev = "genesis"
		}
		key := ""
		if event.IdempotencyKey != nil {
			key = *event.IdempotencyKey
		}
		scope := ""
		if event.ConsentScope != nil {
			scope = *event.ConsentScope
		}
		expected := ChainHash(prev, event.EventType, event.DocumentVersionID,
			int64Value(event.ActorUserID), int64Value(event.OrganizationID), int64Value(event.MerchantID),
			event.PresentedTextSHA256, scope, key, event.OccurredAt.UTC().Format(time.RFC3339Nano))
		if expected != event.IntegrityHash {
			return ErrChainBroken
		}
		previous[chainKey] = event.IntegrityHash
	}
	return nil
}

func queryEvents(ctx context.Context, filter ExportFilter) ([]models.LegalAcceptanceEvent, error) {
	query := model.Query[models.LegalAcceptanceEvent]().OrderBy("id")
	if filter.OrganizationID != nil {
		query = query.WhereEq("organization_id", *filter.OrganizationID)
	}
	if filter.MerchantID != nil {
		query = query.WhereEq("merchant_id", *filter.MerchantID)
	}
	if filter.From != nil {
		query = query.WhereGe("occurred_at", *filter.From)
	}
	if filter.To != nil {
		query = query.WhereLe("occurred_at", *filter.To)
	}
	if filter.EventType != nil {
		query = query.WhereEq("event_type", *filter.EventType)
	}
	all, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}
	if filter.DocumentID == nil {
		return all, nil
	}
	version, err := model.Query[models.LegalDocumentVersion]().WhereEq("document_id", *filter.DocumentID).Get(ctx)
	if err != nil {
		return nil, err
	}
	allowed := make(map[int64]bool, len(version))
	for _, v := range version {
		allowed[v.ID] = true
	}
	out := make([]models.LegalAcceptanceEvent, 0, len(all))
	for _, e := range all {
		if allowed[e.DocumentVersionID] {
			out = append(out, e)
		}
	}
	return out, nil
}
