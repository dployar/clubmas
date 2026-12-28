package billing

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrBillingExportUnauthorized = errors.New("exportación contable no autorizada")
	ErrBillingExportUnavailable  = errors.New("descarga contable no disponible o expirada")
)

type BillingExportFilter struct {
	OrganizationID int64      `json:"organization_id"`
	From           *time.Time `json:"from,omitempty"`
	To             *time.Time `json:"to,omitempty"`
	RecordKind     *string    `json:"record_kind,omitempty"`
	FiscalStatus   *string    `json:"fiscal_document_status,omitempty"`
	MaxRecordID    *int64     `json:"max_record_id,omitempty"`
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func organizationRecords(ctx context.Context, organizationID int64) ([]models.BillingRecord, error) {
	subscriptions, err := model.Query[models.Subscription]().WhereEq("organization_id", organizationID).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(subscriptions) == 0 {
		return []models.BillingRecord{}, nil
	}
	subscriptionIDs := make([]int64, 0, len(subscriptions))
	for _, s := range subscriptions {
		subscriptionIDs = append(subscriptionIDs, s.ID)
	}
	periods, err := model.Query[models.BillingPeriod]().WhereIn("subscription_id", subscriptionIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(periods) == 0 {
		return []models.BillingRecord{}, nil
	}
	periodIDs := make([]int64, 0, len(periods))
	periodByID := map[int64]models.BillingPeriod{}
	for _, p := range periods {
		periodIDs = append(periodIDs, p.ID)
		periodByID[p.ID] = p
	}
	records, err := model.Query[models.BillingRecord]().WhereIn("billing_period_id", periodIDs).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]models.BillingRecord, 0, len(records))
	for _, r := range records {
		period := periodByID[r.BillingPeriodID]
		if r.CreatedAt.Before(period.StartsOn) {
			// keep record; time filtering uses period start below
		}
		out = append(out, r)
	}
	return out, nil
}

func filterBillingRecords(ctx context.Context, records []models.BillingRecord, filter BillingExportFilter) ([]models.BillingRecord, error) {
	periodIDs := make([]int64, 0, len(records))
	for _, r := range records {
		periodIDs = append(periodIDs, r.BillingPeriodID)
	}
	periodByID := map[int64]models.BillingPeriod{}
	if len(periodIDs) > 0 {
		periods, err := model.Query[models.BillingPeriod]().WhereIn("id", periodIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, p := range periods {
			periodByID[p.ID] = p
		}
	}
	out := make([]models.BillingRecord, 0, len(records))
	for _, r := range records {
		if filter.RecordKind != nil && r.RecordKind != *filter.RecordKind {
			continue
		}
		if filter.FiscalStatus != nil && r.FiscalDocumentStatus != *filter.FiscalStatus {
			continue
		}
		if filter.MaxRecordID != nil && r.ID > *filter.MaxRecordID {
			continue
		}
		period := periodByID[r.BillingPeriodID]
		if filter.From != nil && period.StartsOn.Before(*filter.From) {
			continue
		}
		if filter.To != nil && period.StartsOn.After(*filter.To) {
			continue
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func marshalBillingExport(orgID int64, records []models.BillingRecord) ([]byte, error) {
	return json.Marshal(struct {
		OrganizationID int64                  `json:"organization_id"`
		InternalNotice string                 `json:"notice"`
		Records        []models.BillingRecord `json:"records"`
	}{
		OrganizationID: orgID,
		InternalNotice: "Comprobantes internos no fiscales; IVA/RUC/timbrado/SIFEN pendientes de validación contable.",
		Records:        records,
	})
}

// GenerateBillingExport genera una exportación contable autorizada y auditada.
func GenerateBillingExport(ctx context.Context, adminID int64, filter BillingExportFilter, ip string) (*models.BillingExport, string, error) {
	if adminID <= 0 || filter.OrganizationID <= 0 {
		return nil, "", ErrBillingExportUnauthorized
	}
	now := date.Now(ctx).UTC()
	if filter.To == nil || filter.To.After(now) {
		limit := now
		filter.To = &limit
	}
	all, err := organizationRecords(ctx, filter.OrganizationID)
	if err != nil {
		return nil, "", err
	}
	records, err := filterBillingRecords(ctx, all, filter)
	if err != nil {
		return nil, "", err
	}
	maxID := int64(0)
	for _, r := range records {
		if r.ID > maxID {
			maxID = r.ID
		}
	}
	if len(records) > 0 {
		filter.MaxRecordID = &maxID
	}
	payload, err := marshalBillingExport(filter.OrganizationID, records)
	if err != nil {
		return nil, "", err
	}
	tokenBytes := make([]byte, 24)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, "", err
	}
	rawToken := hex.EncodeToString(tokenBytes)
	filtersJSON := models.JSON{}
	rawFilters, err := json.Marshal(filter)
	if err != nil {
		return nil, "", err
	}
	if err := json.Unmarshal(rawFilters, &filtersJSON); err != nil {
		return nil, "", err
	}
	export := models.BillingExport{
		RequestedBy:       adminID,
		OrganizationID:    filter.OrganizationID,
		Filters:           filtersJSON,
		SHA256:            sha256Hex(string(payload)),
		RowCount:          len(records),
		DownloadTokenHash: sha256Hex(rawToken),
		ExpiresAt:         now.Add(15 * time.Minute),
	}
	payloadSHA := export.SHA256
	var created *models.BillingExport
	err = db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Create(tx, &export); err != nil {
			return err
		}
		created = &export
		return writeBillingAudit(tx, adminID, "billing.export.created", export.ID, map[string]any{
			"organization_id": filter.OrganizationID,
			"sha256":          payloadSHA,
			"row_count":       export.RowCount,
		}, ip)
	})
	if err != nil {
		return nil, "", err
	}
	return created, rawToken, nil
}

// DownloadBillingExport valida token de un solo uso y devuelve el archivo.
func DownloadBillingExport(ctx context.Context, exportID, adminID int64, token string) ([]byte, string, error) {
	if adminID <= 0 || token == "" {
		return nil, "", ErrBillingExportUnauthorized
	}
	export, err := model.Query[models.BillingExport]().Find(ctx, exportID)
	if db.IsNotFound(err) {
		return nil, "", ErrBillingExportUnavailable
	}
	if err != nil {
		return nil, "", err
	}
	tokenHash := sha256Hex(token)
	if export.RequestedBy != adminID ||
		subtle.ConstantTimeCompare([]byte(export.DownloadTokenHash), []byte(tokenHash)) != 1 ||
		export.DownloadedAt != nil {
		return nil, "", ErrBillingExportUnauthorized
	}
	if date.Now(ctx).After(export.ExpiresAt) {
		return nil, "", ErrBillingExportUnavailable
	}
	var filter BillingExportFilter
	rawFilters, err := json.Marshal(export.Filters)
	if err != nil {
		return nil, "", err
	}
	if err := json.Unmarshal(rawFilters, &filter); err != nil {
		return nil, "", err
	}
	filter.OrganizationID = export.OrganizationID
	all, err := organizationRecords(ctx, export.OrganizationID)
	if err != nil {
		return nil, "", err
	}
	records, err := filterBillingRecords(ctx, all, filter)
	if err != nil {
		return nil, "", err
	}
	payload, err := marshalBillingExport(export.OrganizationID, records)
	if err != nil {
		return nil, "", err
	}
	if sha256Hex(string(payload)) != export.SHA256 {
		return nil, "", errors.New("el checksum de la exportación no coincide")
	}
	now := date.Now(ctx)
	res, err := db.Exec(ctx,
		"UPDATE billing_exports SET downloaded_at = ?, updated_at = ? WHERE id = ? AND downloaded_at IS NULL",
		now, now, export.ID)
	if err != nil {
		return nil, "", err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, "", err
	}
	if affected != 1 {
		return nil, "", ErrBillingExportUnauthorized
	}
	return payload, export.SHA256, nil
}

func writeBillingAudit(ctx context.Context, actorID int64, action string, auditableID int64, details map[string]any, ip string) error {
	return model.Create(ctx, &models.AuditLog{
		UserID:        &actorID,
		Action:        action,
		AuditableType: "billing_export",
		AuditableID:   auditableID,
		Details:       models.JSON(details),
		IP:            truncateIP(ip),
	})
}

func truncateIP(raw string) string {
	// exported evidence logs must not retain complete client IPs
	if raw == "" {
		return ""
	}
	parts := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == '.' {
			parts++
			if parts == 3 {
				return raw[:i] + ".0"
			}
		}
	}
	if len(raw) > 8 {
		return raw[:8] + "::/64"
	}
	return raw
}

var _ = fmt.Sprintf
