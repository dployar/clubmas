package unit_test

import (
	"encoding/json"
	"testing"

	"app/models"
)

func TestAuditLogJSONSerialization(t *testing.T) {
	details := models.JSON{"action": "create_benefit", "benefit_id": 42}

	data, err := json.Marshal(details)
	if err != nil {
		t.Fatalf("no se pudo serializar detalles: %v", err)
	}

	var decoded models.JSON
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("no se pudo deserializar detalles: %v", err)
	}

	if decoded["action"] != "create_benefit" {
		t.Fatalf("esperaba create_benefit, obtuvo %v", decoded["action"])
	}
}

func TestAuditLogModelFields(t *testing.T) {
	log := models.AuditLog{
		Action:          "test_action",
		AuditableType:   "benefit",
		AuditableID:     7,
		Details:         models.JSON{"key": "value"},
		IP:              "127.0.0.1",
	}

	if log.Action != "test_action" {
		t.Fatalf("action mismatch: %s", log.Action)
	}
	if log.AuditableType != "benefit" {
		t.Fatalf("auditable_type mismatch: %s", log.AuditableType)
	}
	if log.AuditableID != 7 {
		t.Fatalf("auditable_id mismatch: %d", log.AuditableID)
	}
	if log.IP != "127.0.0.1" {
		t.Fatalf("ip mismatch: %s", log.IP)
	}
}
