package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/services/avatars"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Head: head.Config{
			Defaults: head.Head{
				Description: "Beneficios y cupones digitales para equipos y clientes.",
				Canonical:   head.CurrentURL(),
				Type:        "website",
				SiteName:    "Club Más",
				TwitterCard: "summary_large_image",
				Robots:      "index, follow",
			},
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r.Context())

	avatar := avatars.Avatar{}
	if user != nil {
		avatar = services.From(r).Avatars().Build(avatars.Target{
			Kind: avatars.KindUser,
			ID:   user.ID,
			Name: user.Name,
		}, publicIDOf(user.AvatarPublicID))
	}

	return inertia.Props{
		"name":        config.From(r).App.Name,
		"status":      r.Session().Get("status"),
		"auth.user":   user,
		"auth.avatar": avatar,
	}, nil
}

func publicIDOf(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
