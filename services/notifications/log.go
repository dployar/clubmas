package notifications

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// Log registra un correo transaccional enviado. Nunca incluye datos personales
// innecesarios más allá del correo del destinatario.
func Log(ctx context.Context, userID *int64, recipientEmail, kind, subject string) error {
	now := time.Now()
	return model.Create(ctx, &models.Notification{
		UserID:         userID,
		RecipientEmail: recipientEmail,
		Kind:           kind,
		Subject:        subject,
		SentAt:         &now,
	})
}
