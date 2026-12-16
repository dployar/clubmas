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
		AssertSee(`property="og:title"`)

	client.Get("/robots.txt").
		AssertOK().
		AssertSee("Disallow: /admin").
		AssertSee("Disallow: /organization").
		AssertSee("Disallow: /merchant").
		AssertSee("Disallow: /app").
		AssertSee("Sitemap:")

	client.Get("/sitemap.xml").
		AssertOK().
		AssertSee("<urlset").
		AssertSee("<loc>")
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
}
