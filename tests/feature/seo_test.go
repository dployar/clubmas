package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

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

func TestPublicSiteUsesSeparatePlatformAndCanonicalOrigins(t *testing.T) {
	t.Setenv("NONIFY_PUBLIC_URL", "https://nonify.app")
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "https://app.nonify.app"}))

	client.Get("/").
		AssertOK().
		AssertSee(`rel="canonical" href="https://nonify.app/"`).
		AssertSee(`href="https://app.nonify.app/login"`)

	client.Get("/robots.txt").AssertOK().AssertSee("Sitemap: https://nonify.app/sitemap.xml")
	client.Get("/sitemap.xml").AssertOK().AssertSee("<loc>https://nonify.app/</loc>")

	for _, path := range []string{"/precios", "/preguntas-frecuentes"} {
		client.Get(path).AssertOK().
			AssertSee(`href="https://app.nonify.app/login"`).
			AssertSee(`rel="canonical" href="https://nonify.app`)
	}
	client.Get("/sitemap.xml").AssertOK().AssertDontSee("app.nonify.app")
}
