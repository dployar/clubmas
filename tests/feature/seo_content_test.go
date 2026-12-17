package feature_test

import (
	"testing"

	"app/services/site"
	"app/tests"
)

func TestGatedPagesReturnNotFoundUntilPublished(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/empresas", "/comercios", "/colaboradores", "/recursos", "/privacidad", "/terminos"} {
		client.Get(path).AssertNotFound()
	}
}

func TestPublishedCommercialPagesRender(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"commercial"},
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/empresas").
		AssertOK().
		AssertSee("Beneficios que tu equipo realmente usa").
		AssertSee(`rel="canonical"`)

	client.Get("/comercios").
		AssertOK().
		AssertSee("Llegá a comunidades de colaboradores")

	client.Get("/colaboradores").
		AssertOK().
		AssertSee("Tus beneficios, en un solo lugar")
}

func TestLegalPageNeedsFileApprovalEvenWhenPublished(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"privacy", "terms"},
	}); err != nil {
		t.Fatal(err)
	}

	// Los textos embebidos siguen en borrador (approved=false): la publicación
	// no puede habilitarlos.
	client.Get("/privacidad").AssertNotFound()
	client.Get("/terminos").AssertNotFound()
}

func TestFAQPageRendersVisibleQuestions(t *testing.T) {
	client := tests.New(t)

	client.Get("/preguntas-frecuentes").
		AssertOK().
		AssertSee("¿Qué es Nonify?").
		AssertSee("¿Cuánto cuesta Nonify para una empresa?").
		AssertSee("FAQPage")
}

func TestResourcesStayHiddenUntilApproved(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"resources"},
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/recursos").AssertOK()
	client.Get("/recursos/beneficios-corporativos-paraguay").AssertNotFound()
}
