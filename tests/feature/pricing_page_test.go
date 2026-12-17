package feature_test

import (
	"strings"
	"testing"

	"app/services/site"
	"app/tests"
)

func TestPricingPageRendersApprovedConditions(t *testing.T) {
	client := tests.New(t)

	body := client.Get("/precios").
		AssertOK().
		AssertSee("Beneficios corporativos al alcance de cualquier empresa.").
		AssertSee(`id="pricing-calculator"`).
		AssertSee(`data-minimum="150000"`).
		AssertSee(`data-included="15"`).
		AssertSee(`data-extra="10000"`).
		AssertSee(`data-discount="10"`).
		AssertSee(`data-vat="10"`).
		AssertSee("Gs. 150.000").
		AssertSee("30 días de prueba").
		AssertSee("Gs. 165.000").
		AssertSee(`rel="canonical"`).
		AssertSee(`content="noindex, nofollow"`).
		Body

	if strings.Contains(body, "aggregateRating") {
		t.Error("no debe incluir valoraciones ficticias")
	}
	if !strings.Contains(body, `"price":"150000"`) || !strings.Contains(body, `"priceCurrency":"PYG"`) {
		t.Error("el schema debe declarar el precio real en PYG")
	}
	if !strings.Contains(body, `"billingDuration":"P1M"`) || !strings.Contains(body, `"unitCode":"MON"`) {
		t.Error("el schema debe declarar periodicidad mensual")
	}
	if !strings.Contains(body, `"valueAddedTaxIncluded":false`) {
		t.Error("el schema debe declarar que el IVA no está incluido")
	}
	if !strings.Contains(body, `"logo":"https://nonify.app/favicon.svg"`) {
		t.Error("el schema debe incluir el logotipo oficial")
	}
}

func TestPricingPageIsNotInSitemapUntilApproved(t *testing.T) {
	client := tests.New(t)

	client.Get("/sitemap.xml").AssertOK().AssertDontSee("/precios")
}

func TestPricingAppearsInNavigationAndHomeSummary(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertSee(`href="/precios"`).
		AssertSee("Gs. 150.000")
}

func TestPricingStaysUnindexedWhileUnapprovedEvenIfPublished(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"pricing"},
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/precios").
		AssertOK().
		AssertSee(`content="noindex, nofollow"`).
		AssertSee(`rel="canonical"`)

	client.Get("/sitemap.xml").AssertOK().AssertDontSee("/precios")
}
