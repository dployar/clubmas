package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"

	"app/models"
	"app/tests"
)

func TestLandingShowsRequiredSections(t *testing.T) {
	client := tests.New(t)

	response := client.Get("/").AssertOK()

	for _, text := range []string{
		"El club de beneficios que tu equipo sí usa.",
		"Afiliá a tu empresa",
		"Ver cómo funciona",
		"Cómo funciona",
		"Para empresas",
		"Para colaboradores",
		"Comercios aliados",
		"30 días",
		"10.000",
		"Afiliación gratuita",
		"Solicitar demo",
	} {
		response = response.AssertSee(text)
	}
}

func TestLandingHidesCategoriesWithoutBenefits(t *testing.T) {
	client := tests.New(t)
	now := date.Now(client.Context())

	merchant := createMerchant(t, client, "Comercio landing", models.MerchantActive)
	withBenefits := createCategory(t, client, "Con beneficios")
	createBenefit(t, client, merchant, withBenefits, "Beneficio landing", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

	empty := createCategory(t, client, "Sin beneficios")

	client.Get("/").
		AssertOK().
		AssertSee(withBenefits.Name).
		AssertDontSee(empty.Name)
}
