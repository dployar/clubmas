package commands

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services/tenancy"
)

type BootstrapAdmin struct{}

func (*BootstrapAdmin) Name() string { return "admin:bootstrap" }

func (*BootstrapAdmin) Description() string {
	return "Create the first platform administrator from the local console"
}

func (*BootstrapAdmin) Run(ctx context.Context, c *console.Console) error {
	email, err := c.Ask(ctx, "Correo del primer administrador", console.Required())
	if err != nil {
		return err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 255 {
		return errors.New("ingresá una dirección de correo válida")
	}
	password, err := c.Secret(ctx, "Contraseña inicial", console.Required())
	if err != nil {
		return err
	}
	if len(password) < 16 || len(password) > 72 {
		return errors.New("la contraseña inicial debe tener entre 16 y 72 bytes")
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Serialize concurrent bootstrap attempts, including when users is empty.
		if _, err := db.Exec(ctx, "LOCK TABLE users IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		exists, err := model.Query[models.User]().WhereEq("is_superadmin", true).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			return errors.New("ya existe un administrador de plataforma")
		}
		user := models.User{
			Name:         "Administrador de plataforma",
			Email:        email,
			Password:     hashed,
			IsSuperadmin: true,
		}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
		return tenancy.Write(ctx, nil, "platform.admin.bootstrapped", "user", user.ID, nil, "")
	})
	if err != nil {
		return err
	}
	c.Line("Administrador creado. Iniciá sesión y verificá el correo para acceder al panel.")
	return nil
}
