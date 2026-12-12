package public

import (
	"fmt"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Robots publica el fichero robots.txt con los paneles privados excluidos.
func Robots(r *web.Request) *web.Response {
	base := config.From(r).App.URL

	body := strings.Join([]string{
		"User-agent: *",
		"Allow: /",
		"Disallow: /admin",
		"Disallow: /organization",
		"Disallow: /merchant",
		"Disallow: /app",
		"Disallow: /enroll",
		"",
		"Sitemap: " + base + "/sitemap.xml",
		"",
	}, "\n")

	response := web.Text(body)
	response.Header.Set("Content-Type", "text/plain; charset=utf-8")

	return response
}

// Sitemap publica las URLs públicas indexables.
func Sitemap(r *web.Request) *web.Response {
	base := config.From(r).App.URL

	merchants, err := model.Query[models.Merchant]().WhereEq("status", models.MerchantActive).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	benefits, err := visibleBenefits(r).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	body.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	writeURL(&body, base+"/")
	for _, merchant := range merchants {
		writeURL(&body, fmt.Sprintf("%s/merchants/%d", base, merchant.ID))
	}
	for _, benefit := range benefits {
		writeURL(&body, fmt.Sprintf("%s/benefits/%d", base, benefit.ID))
	}
	body.WriteString(`</urlset>`)

	response := web.Text(body.String())
	response.Header.Set("Content-Type", "application/xml; charset=utf-8")

	return response
}

func writeURL(body *strings.Builder, location string) {
	body.WriteString("<url><loc>")
	body.WriteString(location)
	body.WriteString("</loc></url>")
}
