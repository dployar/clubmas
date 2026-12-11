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
