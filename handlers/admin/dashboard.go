package admin

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services/reports"
)

// Dashboard muestra los indicadores generales de la plataforma.
func Dashboard(r *web.Request) *web.Response {
	metrics, err := reports.Platform(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{"metrics": metrics})
}
