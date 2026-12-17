package site

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const landingKey = "landing"

var measurementIDPattern = regexp.MustCompile(`^G-[A-Z0-9]{4,}$`)

// Landing agrupa los datos configurables del sitio público.
type Landing struct {
	ContactEmail      string   `json:"contact_email"`
	ContactPhone      string   `json:"contact_phone"`
	Instagram         string   `json:"instagram"`
	Facebook          string   `json:"facebook"`
	TermsURL          string   `json:"terms_url"`
	PrivacyURL        string   `json:"privacy_url"`
	FAQURL            string   `json:"faq_url"`
	FeaturedBenefitID int64    `json:"featured_benefit_id"`
	VerifiedProfiles  []string `json:"verified_profiles"`
	PublishedPages    []string `json:"published_pages"`
	UpdatedAt         string   `json:"updated_at"`

	// AnalyticsID y AnalyticsEnabled no se persisten: se derivan del entorno.
	// GA4 permanece deshabilitado salvo habilitación explícita e identificador válido.
	AnalyticsID      string `json:"-"`
	AnalyticsEnabled bool   `json:"-"`

	// LinkablePaths se calcula al cargar la configuración para que las
	// plantillas enlacen solo rutas públicas efectivamente disponibles.
	LinkablePaths []string `json:"-"`
}

// AnalyticsEnabledFromEnv indica si la integración se habilitó explícitamente.
func AnalyticsEnabledFromEnv() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("GA4_ENABLED")), "true")
}

// ValidMeasurementID valida el formato público de un identificador GA4.
func ValidMeasurementID(id string) bool {
	return measurementIDPattern.MatchString(strings.TrimSpace(id))
}

// IsPublished indica si una página aprobada puede publicarse.
func (l Landing) IsPublished(key string) bool {
	return slices.Contains(l.PublishedPages, key)
}

// SameAs devuelve los perfiles oficiales declarados y verificados.
func (l Landing) SameAs() []string {
	var profiles []string
	for _, profile := range l.VerifiedProfiles {
		if profile != "" {
			profiles = append(profiles, profile)
		}
	}

	return profiles
}

// LoadLanding devuelve la configuración pública, con valores por defecto.
func LoadLanding(ctx context.Context) (Landing, error) {
	settings := Landing{
		ContactEmail:   "hola@nonify.app",
		ContactPhone:   "+595992043157",
		TermsURL:       "/terminos",
		PrivacyURL:     "/privacidad",
		FAQURL:         "/preguntas-frecuentes",
		PublishedPages: []string{},
	}

	setting, err := model.Query[models.SiteSetting]().WhereEq("key", landingKey).First(ctx)
	if db.IsNotFound(err) {
		return finalizeLanding(settings)
	}
	if err != nil {
		return Landing{}, err
	}

	raw, err := json.Marshal(setting.Value)
	if err != nil {
		return Landing{}, err
	}
	if err := json.Unmarshal(raw, &settings); err != nil {
		return Landing{}, err
	}

	return finalizeLanding(settings)
}

func finalizeLanding(settings Landing) (Landing, error) {
	settings = withAnalytics(settings)
	if err := attachLinkablePaths(&settings); err != nil {
		return Landing{}, err
	}

	return settings, nil
}

// withAnalytics deriva la configuración GA4 del entorno sin persistirla.
func withAnalytics(settings Landing) Landing {
	id := strings.TrimSpace(os.Getenv("GA4_MEASUREMENT_ID"))
	settings.AnalyticsID = ""
	settings.AnalyticsEnabled = false
	if AnalyticsEnabledFromEnv() && ValidMeasurementID(id) {
		settings.AnalyticsID = id
		settings.AnalyticsEnabled = true
	}

	return settings
}

// SaveLanding guarda la configuración pública del sitio.
func SaveLanding(ctx context.Context, settings Landing) error {
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}

	value := models.JSON{}
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}

	setting, err := model.Query[models.SiteSetting]().WhereEq("key", landingKey).First(ctx)
	if db.IsNotFound(err) {
		return model.Create(ctx, &models.SiteSetting{Key: landingKey, Value: value})
	}
	if err != nil {
		return err
	}

	return model.Update(ctx, &setting, db.Values{"value": value})
}
