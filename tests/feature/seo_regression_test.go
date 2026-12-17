package feature_test

import (
	"strings"
	"testing"

	"app/services/site"
	"app/tests"
)

// TestPublicSurfaceMetadataLinksAndHeadings recorre las rutas públicas
// disponibles y comprueba metadatos, un único H1 y que no haya enlaces
// internos rotos.
func TestPublicSurfaceMetadataLinksAndHeadings(t *testing.T) {
	client := tests.New(t)
	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"commercial", "resources"},
	}); err != nil {
		t.Fatal(err)
	}

	paths := []string{
		"/",
		"/preguntas-frecuentes",
		"/empresas",
		"/comercios",
		"/colaboradores",
		"/recursos",
	}

	checked := map[string]bool{}
	for _, path := range paths {
		body := client.Get(path).AssertOK().Body
		assertSEOHead(t, path, body)
		assertSingleH1(t, path, body)
		assertNoBrokenInternalLinks(t, client, path, body, checked)
	}
}

func TestSocialImageAndIconsResolve(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{
		"/images/og/nonify-og-1200x630.png",
		"/favicon.ico",
		"/favicon.svg",
		"/icons/apple-touch-icon.png",
		"/manifest.webmanifest",
	} {
		client.Get(path).AssertOK()
	}
}

func TestSingleFontStrategy(t *testing.T) {
	client := tests.New(t)
	body := client.Get("/").Body

	if got := strings.Count(body, "fonts.bunny.net/css"); got != 1 {
		t.Errorf("se esperaba una sola hoja de tipografías, se encontraron %d", got)
	}
	if strings.Contains(body, "fonts.googleapis.com") {
		t.Error("no debe cargarse Google Fonts además de Bunny Fonts")
	}
}

func TestPublicCopyAvoidsPlaceholdersAndUsesApprovedPricing(t *testing.T) {
	client := tests.New(t)
	body := client.Get("/preguntas-frecuentes").Body

	for _, forbidden := range []string{"Lorem ipsum", "TODO", "TKTK", "???"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("la copia pública contiene un placeholder: %q", forbidden)
		}
	}
	for _, approved := range []string{"150.000", "10.000", "30 días", "10%"} {
		if !strings.Contains(body, approved) {
			t.Errorf("la FAQ no refleja la condición comercial aprobada: %q", approved)
		}
	}
}
