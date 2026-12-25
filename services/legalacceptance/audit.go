package legalacceptance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"strings"

	"go.laravel.com/model"

	"app/models"
	"app/services/tenancy"
)

// TruncateIP reduce una IP a /24 (IPv4) o /64 (IPv6) para minimizar datos personales.
func TruncateIP(raw string) *string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	ip := net.ParseIP(raw)
	if ip == nil {
		return nil
	}
	if v4 := ip.To4(); v4 != nil {
		value := fmt.Sprintf("%d.%d.%d.0/24", v4[0], v4[1], v4[2])
		return &value
	}
	v6 := ip.To16()
	value := fmt.Sprintf("%x:%x:%x:%x::/64",
		uint16(v6[0])<<8|uint16(v6[1]),
		uint16(v6[2])<<8|uint16(v6[3]),
		uint16(v6[4])<<8|uint16(v6[5]),
		uint16(v6[6])<<8|uint16(v6[7]))
	return &value
}

// UAFamily conserva solo la familia del navegador, truncada a 64 caracteres.
func UAFamily(raw string) *string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	upper := strings.ToUpper(raw)
	family := "other"
	switch {
	case strings.Contains(upper, "CHROM"):
		family = "chromium"
	case strings.Contains(upper, "FIREFOX"):
		family = "firefox"
	case strings.Contains(upper, "WEBKIT") || strings.Contains(upper, "SAFARI"):
		family = "webkit"
	}
	return &family
}

// ChainHash calcula el hash encadenado del evento con su predecesor.
func ChainHash(previous, eventType string, versionID, actorID, orgID, merchantID int64, sha, scope, key, occurred string) string {
	canonical := strings.Join([]string{
		previous, eventType,
		fmt.Sprintf("%d", versionID),
		fmt.Sprintf("%d", actorID),
		fmt.Sprintf("%d", orgID),
		fmt.Sprintf("%d", merchantID),
		sha, scope, key, occurred,
	}, "|")
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:])
}

// LastChainHash devuelve el integrity_hash del último evento del mismo actor y tenant.
func LastChainHash(ctx context.Context, actorID int64, orgID, merchantID int64) (string, error) {
	query := model.Query[models.LegalAcceptanceEvent]().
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
		return "", err
	}
	if len(events) == 0 {
		return "genesis", nil
	}
	return events[0].IntegrityHash, nil
}

// AuditWrite registra operaciones administrativas sin datos personales en detalles.
func AuditWrite(ctx context.Context, actor *int64, action, kind string, id int64, details map[string]any, ip string) error {
	return tenancy.Write(ctx, actor, action, kind, id, details, ip)
}
