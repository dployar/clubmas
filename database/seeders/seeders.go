package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
	{Name: "roles", Run: Roles},
	{Name: "demo", Run: Demo},
}

func database(ctx context.Context) error {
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
