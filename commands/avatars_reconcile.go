package commands

import (
	"context"
	"strconv"

	"go.laravel.com/console"
	"go.laravel.com/queue"

	"app/jobs"
	"app/services"
	"app/services/avatars"
)

// AvatarsReconcile reporta el estado de avatares y tareas pendientes en modo
// dry-run. No elimina ni modifica recursos de Cloudinary.
type AvatarsReconcile struct{}

func (*AvatarsReconcile) Name() string { return "avatars:reconcile" }
func (*AvatarsReconcile) Description() string {
	return "Reporta avatares legados y limpiezas pendientes (dry-run)"
}

func (*AvatarsReconcile) Run(ctx context.Context, c *console.Console) error {
	service := services.From(ctx).Avatars()
	report, err := service.Reconcile(ctx)
	if err != nil {
		return err
	}
	c.Line("Modo dry-run: no se eliminan ni modifican recursos.")
	c.Line("Entorno configurado: " + service.RootFolder())
	c.Line("Referencias en el entorno actual: " + strconv.Itoa(report.CurrentEnvironment))
	c.Line("Referencias legadas o de otro entorno (preservadas): " + strconv.Itoa(report.LegacyOrForeign))
	c.Line("Tareas de limpieza pendientes: " + strconv.Itoa(report.PendingTasks))
	for _, sample := range report.LegacySamples {
		c.Line("  legado/ajeno: " + sample)
	}
	return nil
}

// RetryPendingCleanups encola las tareas pendientes una sola vez por ejecución.
func RetryPendingCleanups(ctx context.Context) error {
	tasks, err := avatars.PendingCleanupTasks(ctx, 50)
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if _, err := queue.Dispatch(ctx, jobs.DeleteAvatarAsset{PublicID: task.PublicID}); err != nil {
			return err
		}
	}
	return nil
}
