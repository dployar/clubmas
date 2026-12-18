package bootstrap

import (
	"net/netip"
	"net/url"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	publichandlers "app/handlers/public"
	"app/jobs"
	"app/listeners"
	appmiddleware "app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/services/avatars"
	"app/services/site"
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
			if cfg.App.Env == config.Production {
				if appURL, err := url.Parse(cfg.App.URL); err == nil {
					hosts := []string{appURL.Hostname(), "127.0.0.1"}
					if publicURL, err := url.Parse(publichandlers.SiteURL()); err == nil && publicURL.Hostname() != "" {
						hosts = append(hosts, publicURL.Hostname())
					}
					m.Replace(middleware.TrustHosts{Hosts: hosts})
				}
				for _, candidate := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
					candidate = strings.TrimSpace(candidate)
					if address, err := netip.ParseAddr(candidate); err == nil {
						m.Proxies = append(m.Proxies, address.String())
					}
				}
			}
			m.Global.Append(appmiddleware.SecurityHeaders{})
			m.Web.Append(web.MiddlewareFunc(appmiddleware.VerificationMeta))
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
				SiteName:    "Nonify",
				TwitterCard: "summary_large_image",
				Robots:      "index, follow",
				Images: []head.Image{{
					URL:    "/images/og/nonify-og-1200x630.png",
					Alt:    "Nonify, beneficios y fidelización para equipos y comercios",
					Width:  1200,
					Height: 630,
				}},
				Icons: []head.Icon{
					{Href: "/favicon.ico", Sizes: "any"},
					{Href: "/favicon.svg", Type: "image/svg+xml"},
					head.AppleTouchIcon("/icons/apple-touch-icon.png", "180x180"),
				},
				Manifest: "/manifest.webmanifest",
				Preloads: []head.Preload{
					{Href: "/fonts/inter-latin-400-normal.woff2", As: "font", Type: "font/woff2"},
					{Href: "/fonts/inter-latin-600-normal.woff2", As: "font", Type: "font/woff2"},
					{Href: "/fonts/space-grotesk-latin-700-normal.woff2", As: "font", Type: "font/woff2"},
				},
				Schemas: []head.Schema{site.WebSiteSchema(site.OfficialURL)},
			},
			Errors: func(status int) head.Head {
				return head.Head{Robots: "noindex, nofollow"}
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
