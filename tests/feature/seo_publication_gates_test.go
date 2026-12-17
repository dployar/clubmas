package feature_test

import (
	"testing"

	"app/services/site"
	"app/tests"
)

func TestLegalPagesAreNotLinkedOrIndexedWithoutFileApproval(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"privacy", "terms"},
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/privacidad").AssertNotFound()
	client.Get("/terminos").AssertNotFound()

	client.Get("/sitemap.xml").AssertOK().
		AssertDontSee("/privacidad").
		AssertDontSee("/terminos")

	client.Get("/llms.txt").AssertOK().
		AssertDontSee("/privacidad").
		AssertDontSee("/terminos")

	client.Get("/").AssertOK().
		AssertDontSee(`href="/privacidad"`).
		AssertDontSee(`href="/terminos"`)
}

func TestPublishedCommercialPagesAreLinkedAndIndexed(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"commercial"},
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/").AssertOK().AssertSee(`href="/empresas"`)
	client.Get("/sitemap.xml").AssertOK().AssertSee("/empresas")
	client.Get("/llms.txt").AssertOK().AssertSee("/empresas")
}

func TestResourcesIndexListsOnlyApprovedArticles(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"resources"},
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/recursos").AssertOK()
	client.Get("/sitemap.xml").AssertOK().
		AssertSee("/recursos").
		AssertDontSee("/recursos/beneficios-corporativos-paraguay")
	client.Get("/llms.txt").AssertOK().
		AssertSee("/recursos").
		AssertDontSee("/recursos/beneficios-corporativos-paraguay")
}

func TestPricingEditorialExceptionIsLinkableButNotIndexable(t *testing.T) {
	client := tests.New(t)

	client.Get("/precios").AssertOK().AssertSee(`content="noindex, nofollow"`)
	client.Get("/").AssertOK().AssertSee(`href="/precios"`)
	client.Get("/sitemap.xml").AssertOK().AssertDontSee("/precios")
	client.Get("/llms.txt").AssertOK().AssertSee("/precios")
}
