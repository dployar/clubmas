package avatars

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// recordCleanupTask persiste una eliminación externa fallida para reintento.
func (s *Service) recordCleanupTask(ctx context.Context, publicID string, cause error) {
	if ctx == nil || publicID == "" || cause == nil {
		return
	}
	message := cause.Error()
	if len(message) > 500 {
		message = message[:500]
	}

	task, err := model.Query[models.AvatarCleanupTask]().WhereEq("public_id", publicID).First(ctx)
	if db.IsNotFound(err) {
		_ = model.Create(ctx, &models.AvatarCleanupTask{
			PublicID:  publicID,
			Reason:    "avatar.cleanup",
			Attempts:  0,
			LastError: &message,
		})
		return
	}
	if err != nil {
		return
	}
	_ = model.Update(ctx, &task, db.Values{
		"last_error": message,
		"updated_at": time.Now().UTC(),
	})
}

// RetryCleanup reintenta una eliminación pendiente de forma idempotente.
func (s *Service) RetryCleanup(ctx context.Context, publicID string) error {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" || !s.belongsToEnvironment(publicID) {
		return nil
	}

	task, err := model.Query[models.AvatarCleanupTask]().WhereEq("public_id", publicID).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	if err := s.store.Delete(ctx, publicID); err != nil {
		message := err.Error()
		if len(message) > 500 {
			message = message[:500]
		}
		_ = model.Update(ctx, &task, db.Values{
			"attempts":   task.Attempts + 1,
			"last_error": message,
			"updated_at": time.Now().UTC(),
		})
		return err
	}

	return model.Delete(ctx, &task)
}

// PendingCleanupTasks devuelve las tareas pendientes ordenadas por antigüedad.
func PendingCleanupTasks(ctx context.Context, limit int) ([]models.AvatarCleanupTask, error) {
	if limit <= 0 {
		limit = 50
	}
	return model.Query[models.AvatarCleanupTask]().OrderBy("id").Limit(limit).Get(ctx)
}

// ReconcileReport es el resultado de solo lectura de la conciliación.
type ReconcileReport struct {
	CurrentEnvironment int
	LegacyOrForeign    int
	PendingTasks       int
	LegacySamples      []string
}

// Reconcile detecta referencias legadas/ajenas y tareas pendientes sin borrar nada.
func (s *Service) Reconcile(ctx context.Context) (ReconcileReport, error) {
	report := ReconcileReport{}

	collect := func(values []string) {
		for _, publicID := range values {
			if publicID == "" {
				continue
			}
			if s.belongsToEnvironment(publicID) {
				report.CurrentEnvironment++
				continue
			}
			report.LegacyOrForeign++
			if len(report.LegacySamples) < 10 {
				report.LegacySamples = append(report.LegacySamples, publicID)
			}
		}
	}

	users, err := model.Query[models.User]().WhereNotNull("avatar_public_id").Get(ctx)
	if err != nil {
		return report, err
	}
	for _, user := range users {
		collect([]string{PublicIDOf(user.AvatarPublicID)})
	}

	organizations, err := model.Query[models.Organization]().WhereNotNull("avatar_public_id").Get(ctx)
	if err != nil {
		return report, err
	}
	for _, organization := range organizations {
		collect([]string{PublicIDOf(organization.AvatarPublicID)})
	}

	merchants, err := model.Query[models.Merchant]().WhereNotNull("avatar_public_id").Get(ctx)
	if err != nil {
		return report, err
	}
	for _, merchant := range merchants {
		collect([]string{PublicIDOf(merchant.AvatarPublicID)})
	}

	tasks, err := PendingCleanupTasks(ctx, 1)
	if err != nil {
		return report, err
	}
	if len(tasks) > 0 {
		all, err := PendingCleanupTasks(ctx, 1000)
		if err != nil {
			return report, err
		}
		report.PendingTasks = len(all)
	}

	return report, nil
}
