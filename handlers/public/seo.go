package public

import (
	"fmt"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/site"
)

// Robots publica el fichero robots.txt. No bloquea rutas HTML privadas que ya
// llevan noindex: la autorización sigue siendo la protección real.
func Robots(r *web.Request) *web.Response {
	base := site.BaseURL(config.From(r).App.URL)

	body := strings.Join([]string{
		"User-agent: *",
		"Allow: /",
		"",
		"# Política de IA: búsqueda y recuperación permitidas. El uso para",
		"# entrenamiento se configura por el propietario. Ver /llms.txt.",
		"User-agent: OAI-SearchBot",
		"Allow: /",
		"",
		"User-agent: PerplexityBot",
		"Allow: /",
		"",
		"User-agent: GPTBot",
		"Allow: /",
		"",
		"Sitemap: " + base + "/sitemap.xml",
		"",
	}, "\n")

	response := web.Text(body)
	response.Header.Set("Content-Type", "text/plain; charset=utf-8")
	response.Header.Set("Cache-Control", "public, max-age=3600")

	return response
}

// Sitemap publica las URLs públicas indexables.
func Sitemap(r *web.Request) *web.Response {
	base := site.BaseURL(config.From(r).App.URL)

	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}

	merchants, err := model.Query[models.Merchant]().WhereEq("status", models.MerchantActive).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	benefits, err := visibleBenefits(r).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	articles, err := site.ResourceArticles()
	if err != nil {
		return web.Fail(err)
	}

	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	body.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	pages, err := site.SitemapPages(settings)
	if err != nil {
		return web.Fail(err)
	}
	for _, page := range pages {
		writeURL(&body, base+page.Path)
	}
	resourcesStatus, resourcesFound, err := site.PageStatus(settings, "/recursos")
	if err != nil {
		return web.Fail(err)
	}
	if resourcesFound && resourcesStatus.Indexable {
		for _, article := range articles {
			if article.Approved {
				writeURL(&body, base+"/recursos/"+article.Slug)
			}
		}
	}
	for _, merchant := range merchants {
		writeURL(&body, fmt.Sprintf("%s/merchants/%d", base, merchant.ID))
	}
	for _, benefit := range benefits {
		writeURL(&body, fmt.Sprintf("%s/benefits/%d", base, benefit.ID))
	}
	body.WriteString(`</urlset>`)

	response := web.Text(body.String())
	response.Header.Set("Content-Type", "application/xml; charset=utf-8")
	response.Header.Set("Cache-Control", "public, max-age=300")

	return response
}

func writeURL(body *strings.Builder, location string) {
	body.WriteString("<url><loc>")
	body.WriteString(location)
	body.WriteString("</loc></url>")
}
