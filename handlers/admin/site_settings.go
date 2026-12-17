package admin

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/site"
)

type LandingContent struct {
	ContactEmail      string `json:"contact_email"`
	ContactPhone      string `json:"contact_phone"`
	Instagram         string `json:"instagram"`
	Facebook          string `json:"facebook"`
	TermsURL          string `json:"terms_url"`
	PrivacyURL        string `json:"privacy_url"`
	FAQURL            string `json:"faq_url"`
	FeaturedBenefitID int64  `json:"featured_benefit_id"`
	VerifiedProfiles  string `json:"verified_profiles"`
	PublishedPages    string `json:"published_pages"`
}

func (f *LandingContent) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ContactEmail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.ContactPhone, rule.Max(40)),
		rule.Field(&f.Instagram, rule.Max(255)),
		rule.Field(&f.Facebook, rule.Max(255)),
		rule.Field(&f.TermsURL, rule.Max(255)),
		rule.Field(&f.PrivacyURL, rule.Max(255)),
		rule.Field(&f.FAQURL, rule.Max(255)),
		rule.Field(&f.FeaturedBenefitID, rule.Min(0)),
		rule.Field(&f.VerifiedProfiles, rule.Max(2000)),
		rule.Field(&f.PublishedPages, rule.Max(500)),
	)
}

// ContentShow muestra la administración de contenido público.
func ContentShow(r *web.Request) *web.Response {
	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}

	benefits, err := model.Query[models.Benefit]().WhereEq("status", models.BenefitPublished).OrderBy("title").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Content", inertia.Props{
		"settings": settings,
		"benefits": benefits,
	})
}

// ContentUpdate guarda la configuración pública.
func ContentUpdate(r *web.Request) *web.Response {
	form, err := r.Validate[LandingContent]()
	if err != nil {
		return web.Fail(err)
	}

	if err := site.SaveLanding(r, site.Landing{
		ContactEmail:      form.ContactEmail,
		ContactPhone:      form.ContactPhone,
		Instagram:         form.Instagram,
		Facebook:          form.Facebook,
		TermsURL:          form.TermsURL,
		PrivacyURL:        form.PrivacyURL,
		FAQURL:            form.FAQURL,
		FeaturedBenefitID: form.FeaturedBenefitID,
		VerifiedProfiles:  splitList(form.VerifiedProfiles),
		PublishedPages:    splitList(form.PublishedPages),
		UpdatedAt:         date.Now(r).Format(time.RFC3339),
	}); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Contenido público actualizado.")
	return web.RedirectRoute("admin.content")
}

// splitList convierte una lista separada por comas o saltos de línea en un
// arreglo sin valores vacíos ni espacios sobrantes.
func splitList(value string) []string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r'
	})
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			items = append(items, trimmed)
		}
	}

	return items
}
