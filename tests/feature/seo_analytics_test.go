package feature_test

import (
	"testing"

	"app/tests"
)

func TestConsentMarkupOnlyOnPublicSite(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertSee(`id="nonify-consent"`).
		AssertSee("Aceptar analítica").
		AssertSee("Rechazar").
		AssertSee("Preferencias de cookies")

	client.Get("/login").
		AssertOK().
		AssertDontSee(`id="nonify-consent"`)
}

func TestAnalyticsIsDisabledByDefault(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertSee(`data-ga4-enabled="false"`).
		AssertSee(`data-ga4-id=""`).
		AssertDontSee("googletagmanager.com")
}

func TestAnalyticsRequiresExplicitEnableAndValidID(t *testing.T) {
	t.Setenv("GA4_ENABLED", "true")
	t.Setenv("GA4_MEASUREMENT_ID", "G-TEST123456")

	client := tests.New(t)
	client.Get("/").
		AssertOK().
		AssertSee(`data-ga4-id="G-TEST123456"`).
		AssertSee(`data-ga4-enabled="true"`).
		AssertDontSee("googletagmanager.com")

	t.Setenv("GA4_MEASUREMENT_ID", "identificador-invalido")
	client.Get("/").
		AssertOK().
		AssertSee(`data-ga4-id=""`).
		AssertSee(`data-ga4-enabled="false"`)

	t.Setenv("GA4_MEASUREMENT_ID", "G-TEST123456")
	t.Setenv("GA4_ENABLED", "false")
	client.Get("/").
		AssertOK().
		AssertSee(`data-ga4-enabled="false"`)
}
