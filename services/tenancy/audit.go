package tenancy

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// Write registra una operación sensible en el log de auditoría dentro de la transacción activa.
// Los detalles nunca deben incluir datos personales innecesarios.
func Write(ctx context.Context, userID *int64, action, auditableType string, auditableID int64, details map[string]any, ip string) error {
	return model.Create(ctx, &models.AuditLog{
		UserID:         userID,
		Action:         action,
		AuditableType:  auditableType,
		AuditableID:    auditableID,
		Details:        models.JSON(details),
		IP:             ip,
	})
}
