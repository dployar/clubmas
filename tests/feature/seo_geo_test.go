package feature_test

import (
	"strings"
	"testing"

	"app/services/site"
	"app/tests"
)

func TestLlmsTxtIsFactualAndPlainText(t *testing.T) {
	client := tests.New(t)

	client.Get("/llms.txt").
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("# Nonify").
		AssertSee("Dployar").
		AssertSee("¿Qué es Nonify?").
		AssertSee("/preguntas-frecuentes").
		AssertDontSee("/app").
		AssertDontSee("/admin")
}

func TestSitemapFollowsPublicationGate(t *testing.T) {
	client := tests.New(t)

	client.Get("/sitemap.xml").
		AssertOK().
		AssertSee("/preguntas-frecuentes").
		AssertDontSee("/empresas").
		AssertDontSee("/privacidad")

	if err := site.SaveLanding(client.Context(), site.Landing{
		ContactEmail:   "hola@nonify.app",
		PublishedPages: []string{"commercial"},
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/sitemap.xml").
		AssertOK().
		AssertSee("/empresas").
		AssertDontSee("/privacidad")
}

func TestSecurityHeadersArePresent(t *testing.T) {
	client := tests.New(t)

	response := client.Get("/").AssertOK()
	response.AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin")
	response.AssertHeader("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
	response.AssertHeaderContains("Content-Security-Policy-Report-Only", "default-src 'self'")
	// En HTTP no se anuncia HSTS.
	response.AssertHeaderMissing("Strict-Transport-Security")
}

func TestVerificationMetaOnlyAppearsWhenConfigured(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertDontSee("google-site-verification")

	t.Setenv("GOOGLE_SITE_VERIFICATION", "token-de-prueba")
	client.Get("/").AssertOK().AssertSee("google-site-verification").AssertSee("token-de-prueba")
}

func TestSessionResponsesAreNotPubliclyCacheable(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/", "/login"} {
		response := client.Get(path).AssertOK()
		if cache := response.Header.Get("Cache-Control"); strings.Contains(cache, "public") {
			t.Errorf("%s no debe ser cacheable públicamente: %q", path, cache)
		}
	}
}

func TestRobotsDeclaresAIPolicy(t *testing.T) {
	client := tests.New(t)

	body := client.Get("/robots.txt").
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("User-agent: OAI-SearchBot").
		AssertSee("User-agent: GPTBot\nDisallow: /").
		AssertSee("User-agent: Google-Extended\nDisallow: /").
		AssertSee("No es un control de acceso").Body

	if strings.Contains(body, "Disallow: /app") {
		t.Error("robots.txt no debe bloquear rutas privadas que llevan noindex")
	}
}

func TestLlmsDeclaresAIPolicy(t *testing.T) {
	client := tests.New(t)

	client.Get("/llms.txt").
		AssertOK().
		AssertSee("## Política de IA").
		AssertSee("no es un control de seguridad").
		AssertSee("/robots.txt")
}

func TestFooterShowsApprovedContactPhoneWhenConfigured(t *testing.T) {
	client := tests.New(t)

	body := client.Get("/").AssertOK().Body
	if !strings.Contains(body, `href="tel:`) || !strings.Contains(body, "595992043157") {
		t.Error("el footer debe mostrar el teléfono de contacto aprobado cuando está configurado")
	}
}
