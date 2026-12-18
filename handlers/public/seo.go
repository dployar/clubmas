package public

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/site"
)

// SiteURL is the optional HTTPS origin for the public site.
func SiteURL() string {
	origin, err := url.Parse(os.Getenv("NONIFY_PUBLIC_URL"))
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" ||
		origin.Port() != "" || origin.User != nil || origin.RawQuery != "" ||
		origin.Fragment != "" || (origin.Path != "" && origin.Path != "/") {
		return ""
	}
	return "https://" + strings.ToLower(origin.Hostname())
}

func publicBase(r *web.Request) string {
	if base := SiteURL(); base != "" {
		return base
	}
	return site.OfficialURL
}

func platformBase(r *web.Request) string {
	if SiteURL() == "" {
		return ""
	}
	return strings.TrimRight(config.From(r).App.URL, "/")
}

// robotsGroups describe la política de rastreo: búsqueda y agentes por
// consulta de usuario permitidos; rastreadores de entrenamiento bloqueados.
// Es una declaración de preferencia, no un control de seguridad ni una
// garantía de exclusión del entrenamiento.
func robotsGroups() []struct{ Agent, Directive string } {
	groups := []struct{ Agent, Directive string }{{"*", "Allow: /"}}
	for _, agent := range aiSearchAgents {
		groups = append(groups, struct{ Agent, Directive string }{agent, "Allow: /"})
	}
	for _, agent := range aiTrainingAgents {
		groups = append(groups, struct{ Agent, Directive string }{agent, "Disallow: /"})
	}

	return groups
}

// Robots publica el fichero robots.txt. No bloquea rutas HTML privadas que ya
// llevan noindex: la autorización sigue siendo la protección real.
func Robots(r *web.Request) *web.Response {
	base := publicBase(r)

	lines := []string{
		"# Política de rastreo: búsqueda y consultas de usuario permitidas;",
		"# rastreadores de entrenamiento bloqueados. No es un control de acceso",
		"# ni garantiza la exclusión del entrenamiento. Ver /llms.txt.",
	}
	for _, group := range robotsGroups() {
		lines = append(lines, "User-agent: "+group.Agent, group.Directive, "")
	}
	lines = append(lines, "Sitemap: "+base+"/sitemap.xml", "")

	response := web.Text(strings.Join(lines, "\n"))
	response.Header.Set("Content-Type", "text/plain; charset=utf-8")
	response.Header.Set("Cache-Control", "public, max-age=3600")

	return response
}

// Sitemap publica las URLs públicas indexables.
func Sitemap(r *web.Request) *web.Response {
	base := publicBase(r)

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
