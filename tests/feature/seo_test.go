package feature_test

import (
	"testing"

	"app/tests"
)

func TestPublicSiteExposesSEOMetadata(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertSee(`rel="canonical"`).
		AssertSee(`property="og:title"`).
		AssertSee(`name="twitter:card"`).
		AssertSee(`application/ld+json`).
		AssertSee(`"Organization"`).
		AssertSee(`"SoftwareApplication"`)

	client.Get("/robots.txt").
		AssertOK().
		AssertSee("Allow: /").
		AssertSee("OAI-SearchBot").
		AssertSee("Sitemap:").
		AssertDontSee("Disallow: /app").
		AssertDontSee("Disallow: /admin")

	client.Get("/sitemap.xml").
		AssertOK().
		AssertSee("<urlset").
		AssertSee("<loc>").
		AssertSee("/preguntas-frecuentes").
		AssertDontSee("/empresas")
}

func TestPrivateRoutesAreNoIndex(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/login", "/register", "/forgot-password"} {
		client.Get(path).
			AssertOK().
			AssertSee(`content="noindex, nofollow"`)
	}
}

func TestUnknownRouteReturnsRealNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/ruta-que-no-existe").
		AssertNotFound().
		AssertSee("404").
		AssertSee("noindex")
}
