package public

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/services/site"
)

const duplicateLeadWindow = 10 * time.Minute

type LeadForm struct {
	Kind                     string `json:"kind"`
	TradeName                string `json:"trade_name"`
	LegalName                string `json:"legal_name"`
	TaxID                    string `json:"tax_id"`
	ContactName              string `json:"contact_name"`
	Position                 string `json:"position"`
	Email                    string `json:"email" transform:"lowercase"`
	Phone                    string `json:"phone"`
	ApproximateBeneficiaries int    `json:"approximate_beneficiaries"`
	ProgramKind              string `json:"program_kind"`
	Message                  string `json:"message"`
	Source                   string `json:"source"`
	MarketingConsent         string `json:"marketing_consent"`
	CompanyWebsite           string `json:"company_website"`
	TurnstileToken           string `json:"cf-turnstile-response"`
}

func (f *LeadForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.LeadOrganization, models.LeadMerchant)),
		rule.Field(&f.TradeName, rule.Required, rule.Max(150)),
		rule.Field(&f.LegalName, rule.Required, rule.Max(200)),
		rule.Field(&f.TaxID, rule.Required, rule.Max(30)),
		rule.Field(&f.ContactName, rule.Required, rule.Max(150)),
		rule.Field(&f.Position, rule.Max(150)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Max(40)),
		rule.Field(&f.ApproximateBeneficiaries, rule.Min(0)),
		rule.Field(&f.Message, rule.Max(2000)),
		rule.Field(&f.Source, rule.Max(40)),
	)
}

// LeadsStore registra una solicitud comercial desde la landing.
func LeadsStore(r *web.Request) *web.Response {
	form, err := r.Validate[LeadForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Honeypot: un humano no completa este campo oculto.
	if strings.TrimSpace(form.CompanyWebsite) != "" {
		return leadAccepted(r)
	}

	if err := verifyTurnstile(r, form.TurnstileToken); err != nil {
		return web.Invalid("cf-turnstile-response", "Completá la verificación antispam e intentá de nuevo.")
	}

	email := strings.ToLower(strings.TrimSpace(form.Email))
	duplicate, err := model.Query[models.CommercialLead]().
		WhereEq("email", email).
		Where("created_at", ">=", date.Now(r).Add(-duplicateLeadWindow)).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if duplicate {
		return leadAccepted(r)
	}

	lead := models.CommercialLead{
		Kind:        form.Kind,
		TradeName:   strings.TrimSpace(form.TradeName),
		LegalName:   strings.TrimSpace(form.LegalName),
		TaxID:       strings.TrimSpace(form.TaxID),
		ContactName: strings.TrimSpace(form.ContactName),
		Email:       email,
		Phone:       strings.TrimSpace(form.Phone),
		Status:      models.LeadNew,
		Source:      optional(strings.TrimSpace(form.Source), "landing"),
		MarketingConsent: strings.TrimSpace(form.MarketingConsent) == "1" ||
			strings.EqualFold(strings.TrimSpace(form.MarketingConsent), "on"),
	}
	if position := strings.TrimSpace(form.Position); position != "" {
		lead.Position = &position
	}
	if form.ApproximateBeneficiaries > 0 {
		lead.ApproximateBeneficiaries = &form.ApproximateBeneficiaries
	}
	if program := strings.TrimSpace(form.ProgramKind); program != "" {
		lead.ProgramKind = &program
	}
	if message := strings.TrimSpace(form.Message); message != "" {
		lead.Message = &message
	}

	// La solicitud se persiste antes de encolar cualquier correo.
	if err := model.Create(r, &lead); err != nil {
		return web.Fail(err)
	}

	queueLeadNotifications(r, lead)

	return leadAccepted(r)
}

func leadAccepted(r *web.Request) *web.Response {
	r.Session().Flash("status", "Recibimos tu solicitud. Nuestro equipo comercial la revisará y se pondrá en contacto contigo.")
	return web.Redirect("/#solicitud")
}

func turnstileSiteKey() string {
	if strings.TrimSpace(os.Getenv("TURNSTILE_SECRET_KEY")) == "" {
		return ""
	}
	return strings.TrimSpace(os.Getenv("TURNSTILE_SITE_KEY"))
}

func queueLeadNotifications(r *web.Request, lead models.CommercialLead) {
	adminURL := fmt.Sprintf("/admin/leads#lead-%d", lead.ID)
	if resolved, err := urls.Route(r, "admin.leads.index"); err == nil {
		adminURL = fmt.Sprintf("%s#lead-%d", resolved, lead.ID)
	}

	if err := mail.To(mail.Address{Name: "Equipo comercial Nonify", Email: "hola@nonify.app"}).
		Queue(r, mails.NewCommercialLead{
			Lead:     lead,
			AdminURL: adminURL,
		}); err != nil {
		slog.Error("no se pudo encolar la notificación interna del prospecto", "error", err, "lead_id", lead.ID)
	}

	privacyURL := ""
	if settings, settingsErr := site.LoadLanding(r); settingsErr == nil {
		if status, found, statusErr := site.PageStatus(settings, "/privacidad"); statusErr == nil && found && status.Linkable {
			privacyURL = site.OfficialURL + "/privacidad"
		}
	}
	if err := mail.To(mail.Address{Name: lead.ContactName, Email: lead.Email}).
		Queue(r, mails.CommercialLeadReceived{
			Name:       lead.ContactName,
			TradeName:  lead.TradeName,
			PrivacyURL: privacyURL,
		}); err != nil {
		slog.Error("no se pudo encolar la confirmación al prospecto", "error", err, "lead_id", lead.ID)
	}
}

func optional(value, fallback string) *string {
	if value == "" {
		value = fallback
	}
	if value == "" {
		return nil
	}
	return &value
}

// verifyTurnstile valida el token de Cloudflare Turnstile cuando ambas claves
// están configuradas. Sin ambas, la protección opcional queda deshabilitada.
func verifyTurnstile(r *web.Request, token string) error {
	if turnstileSiteKey() == "" {
		return nil
	}
	secret := strings.TrimSpace(os.Getenv("TURNSTILE_SECRET_KEY"))
	if strings.TrimSpace(token) == "" {
		return errors.New("missing turnstile token")
	}

	client := http.Client{Timeout: 8 * time.Second}
	response, err := client.PostForm("https://challenges.cloudflare.com/turnstile/v0/siteverify", url.Values{
		"secret":   {secret},
		"response": {token},
		"remoteip": {r.IP()},
	})
	if err != nil {
		return err
	}
	defer response.Body.Close()

	var result struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return err
	}
	if !result.Success {
		return errors.New("turnstile rejected the token")
	}

	return nil
}
