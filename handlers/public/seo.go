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
)

// SiteURL is the optional HTTPS origin for the public site.
func SiteURL() string {
	origin, err := url.Parse(os.Getenv("NONIFY_PUBLIC_URL"))
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" ||
		origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" ||
		(origin.Path != "" && origin.Path != "/") {
		return ""
	}
	return "https://" + origin.Host
}

func publicBase(r *web.Request) string {
	if base := SiteURL(); base != "" {
		return base
	}
	return strings.TrimRight(config.From(r).App.URL, "/")
}

func platformBase(r *web.Request) string {
	if SiteURL() == "" {
		return ""
	}
	return strings.TrimRight(config.From(r).App.URL, "/")
}

// Robots publica el fichero robots.txt con los paneles privados excluidos.
func Robots(r *web.Request) *web.Response {
	base := publicBase(r)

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
	base := publicBase(r)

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
