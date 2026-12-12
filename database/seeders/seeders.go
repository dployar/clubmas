package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// All lista los seeders en orden. Los datos demo solo corren fuera de producción.
var All = []laravel.Seeder{
	{Name: "database", Run: database},
	{Name: "roles", Run: Roles},
	{Name: "demo", Run: Demo},
}

// isProduction indica si la aplicación corre en producción, donde no se crean
// ni se verifican cuentas de demostración.
func isProduction(ctx context.Context) bool {
	return config.From(ctx).App.Env == config.Production
}

func database(ctx context.Context) error {
	if isProduction(ctx) {
		return nil
	}
	_, err := model.Query[models.User]().WhereEq("email", "test@example.com").First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})

	return err
}
