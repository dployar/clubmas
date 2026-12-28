package legalacceptance

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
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
	OrganizationID *int64     `json:"organization_id,omitempty"`
	MerchantID     *int64     `json:"merchant_id,omitempty"`
	From           *time.Time `json:"from,omitempty"`
	To             *time.Time `json:"to,omitempty"`
	DocumentID     *string    `json:"document_id,omitempty"`
	EventType      *string    `json:"event_type,omitempty"`
}

// GenerateExport crea un registro persistente y auditable, y devuelve el token
// de descarga de un solo uso en claro solo en esta respuesta. En base se guarda
// únicamente su SHA-256. No expone URLs públicas ni evidencia de otros tenants.
func GenerateExport(ctx context.Context, adminID int64, filter ExportFilter, ip string) (*models.EvidenceExport, string, error) {
	if adminID <= 0 {
		return nil, "", ErrExportUnauthorized
	}
	orgID := int64Value(filter.OrganizationID)
	merchantID := int64Value(filter.MerchantID)
	if orgID == 0 && merchantID == 0 {
		return nil, "", ErrExportUnauthorized
	}
	if orgID > 0 && merchantID > 0 {
		return nil, "", ErrExportUnauthorized
	}

	// Fijar un límite superior estable para que la descarga posterior coincida
	// exactamente con el contenido exportado aunque entren eventos nuevos.
	now := date.Now(ctx).UTC()
	if filter.To == nil || filter.To.After(now) {
		limit := now
		filter.To = &limit
	}

	all, err := tenantEvents(ctx, orgID, merchantID)
	if err != nil {
		return nil, "", err
	}
	if err := VerifyChain(ctx, all); err != nil {
		return nil, "", err
	}
	events, err := filterEvents(ctx, all, filter)
	if err != nil {
		return nil, "", err
	}

	payload, err := marshalEvents(filter.OrganizationID, filter.MerchantID, events)
	if err != nil {
		return nil, "", err
	}

	tokenBytes := make([]byte, 24)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, "", err
	}
	rawToken := hex.EncodeToString(tokenBytes)

	filters, err := json.Marshal(filter)
	if err != nil {
		return nil, "", err
	}
	var filtersJSON models.JSON
	if err := json.Unmarshal(filters, &filtersJSON); err != nil {
		return nil, "", err
	}

	export := models.EvidenceExport{
		RequestedBy:    adminID,
		OrganizationID: filter.OrganizationID,
		MerchantID:     filter.MerchantID,
		Filters:        filtersJSON,
		SHA256:         SHA256Text(string(payload)),
		RowCount:       len(events),
		DownloadToken:  SHA256Text(rawToken),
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
		return nil, "", err
	}
	return created, rawToken, nil
}

// DownloadPayload valida autorización, token y vigencia, consume el token de
// un solo uso de forma atómica y devuelve el archivo junto con su SHA-256.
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
	tokenHash := SHA256Text(token)
	if export.RequestedBy != adminID ||
		subtle.ConstantTimeCompare([]byte(export.DownloadToken), []byte(tokenHash)) != 1 ||
		export.DownloadedAt != nil {
		return nil, "", ErrExportUnauthorized
	}
	if date.Now(ctx).After(export.ExpiresAt) {
		return nil, "", ErrExportUnavailable
	}

	var filter ExportFilter
	if len(export.Filters) > 0 {
		rawFilters, err := json.Marshal(export.Filters)
		if err != nil {
			return nil, "", err
		}
		if err := json.Unmarshal(rawFilters, &filter); err != nil {
			return nil, "", err
		}
	}
	filter.OrganizationID = export.OrganizationID
	filter.MerchantID = export.MerchantID
	orgID := int64Value(export.OrganizationID)
	merchantID := int64Value(export.MerchantID)
	if orgID == 0 && merchantID == 0 {
		return nil, "", ErrExportUnauthorized
	}

	all, err := tenantEvents(ctx, orgID, merchantID)
	if err != nil {
		return nil, "", err
	}
	if err := VerifyChain(ctx, all); err != nil {
		return nil, "", err
	}
	events, err := filterEvents(ctx, all, filter)
	if err != nil {
		return nil, "", err
	}
	payload, err := marshalEvents(export.OrganizationID, export.MerchantID, events)
	if err != nil {
		return nil, "", err
	}
	if SHA256Text(string(payload)) != export.SHA256 {
		return nil, "", ErrChainBroken
	}

	now := date.Now(ctx)
	res, err := db.Exec(ctx,
		"UPDATE evidence_exports SET downloaded_at = ?, updated_at = ? WHERE id = ? AND downloaded_at IS NULL",
		now, now, export.ID)
	if err != nil {
		return nil, "", err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, "", err
	}
	if affected != 1 {
		return nil, "", ErrExportUnauthorized
	}
	return payload, export.SHA256, nil
}

// VerifyChain comprueba el snapshot presentado y el encadenamiento por tenant.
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
		orgID := int64Value(event.OrganizationID)
		merchantID := int64Value(event.MerchantID)
		chainKey := fmt.Sprintf("%d|%d", orgID, merchantID)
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
			orgID, merchantID, event.PresentedTextSHA256, scope, key,
			event.OccurredAt.UTC().Format(time.RFC3339Nano))
		if expected != event.IntegrityHash {
			return ErrChainBroken
		}
		previous[chainKey] = event.IntegrityHash
	}
	return nil
}

func tenantEvents(ctx context.Context, orgID, merchantID int64) ([]models.LegalAcceptanceEvent, error) {
	query := model.Query[models.LegalAcceptanceEvent]().OrderBy("id")
	if orgID > 0 {
		query = query.WhereEq("organization_id", orgID)
	} else {
		query = query.WhereEq("merchant_id", merchantID)
	}
	return query.Get(ctx)
}

func filterEvents(ctx context.Context, all []models.LegalAcceptanceEvent, filter ExportFilter) ([]models.LegalAcceptanceEvent, error) {
	var allowed map[int64]bool
	if filter.DocumentID != nil {
		versions, err := model.Query[models.LegalDocumentVersion]().WhereEq("document_id", *filter.DocumentID).Get(ctx)
		if err != nil {
			return nil, err
		}
		allowed = make(map[int64]bool, len(versions))
		for _, v := range versions {
			allowed[v.ID] = true
		}
	}
	out := make([]models.LegalAcceptanceEvent, 0, len(all))
	for _, e := range all {
		if filter.From != nil && e.OccurredAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && e.OccurredAt.After(*filter.To) {
			continue
		}
		if filter.EventType != nil && e.EventType != *filter.EventType {
			continue
		}
		if allowed != nil && !allowed[e.DocumentVersionID] {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

func marshalEvents(orgID, merchantID *int64, events []models.LegalAcceptanceEvent) ([]byte, error) {
	return json.Marshal(struct {
		OrganizationID *int64                        `json:"organization_id,omitempty"`
		MerchantID     *int64                        `json:"merchant_id,omitempty"`
		Events         []models.LegalAcceptanceEvent `json:"events"`
	}{orgID, merchantID, events})
}
