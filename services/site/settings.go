package site

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const landingKey = "landing"

// Landing agrupa los datos configurables del sitio público.
type Landing struct {
	ContactEmail      string `json:"contact_email"`
	ContactPhone      string `json:"contact_phone"`
	Instagram         string `json:"instagram"`
	Facebook          string `json:"facebook"`
	TermsURL          string `json:"terms_url"`
	PrivacyURL        string `json:"privacy_url"`
	FAQURL            string `json:"faq_url"`
	FeaturedBenefitID int64  `json:"featured_benefit_id"`
}

// LoadLanding devuelve la configuración pública, con valores por defecto.
func LoadLanding(ctx context.Context) (Landing, error) {
	settings := Landing{
		ContactEmail: "hola@clubmas.com.py",
		ContactPhone: "+595 21 000 000",
		TermsURL:     "/terminos",
		PrivacyURL:   "/privacidad",
		FAQURL:       "/preguntas-frecuentes",
	}

	setting, err := model.Query[models.SiteSetting]().WhereEq("key", landingKey).First(ctx)
	if db.IsNotFound(err) {
		return settings, nil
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

	return settings, nil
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
