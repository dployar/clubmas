package public

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LeadForm struct {
	Kind                     string `json:"kind"`
	TradeName                string `json:"trade_name"`
	LegalName                string `json:"legal_name"`
	TaxID                    string `json:"tax_id"`
	ContactName              string `json:"contact_name"`
	Email                    string `json:"email" transform:"lowercase"`
	Phone                    string `json:"phone"`
	ApproximateBeneficiaries int    `json:"approximate_beneficiaries"`
	ProgramKind              string `json:"program_kind"`
	Message                  string `json:"message"`
}

func (f *LeadForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.LeadOrganization, models.LeadMerchant)),
		rule.Field(&f.TradeName, rule.Required, rule.Max(150)),
		rule.Field(&f.LegalName, rule.Required, rule.Max(200)),
		rule.Field(&f.TaxID, rule.Required, rule.Max(30)),
		rule.Field(&f.ContactName, rule.Required, rule.Max(150)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Max(40)),
		rule.Field(&f.ApproximateBeneficiaries, rule.Min(0)),
		rule.Field(&f.Message, rule.Max(2000)),
	)
}

// LeadsStore registra una solicitud comercial desde la landing.
func LeadsStore(r *web.Request) *web.Response {
	form, err := r.Validate[LeadForm]()
	if err != nil {
		return web.Fail(err)
	}

	lead := models.CommercialLead{
		Kind:        form.Kind,
		TradeName:   strings.TrimSpace(form.TradeName),
		LegalName:   strings.TrimSpace(form.LegalName),
		TaxID:       strings.TrimSpace(form.TaxID),
		ContactName: strings.TrimSpace(form.ContactName),
		Email:       strings.TrimSpace(form.Email),
		Phone:       strings.TrimSpace(form.Phone),
		Status:      models.LeadNew,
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

	if err := model.Create(r, &lead); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Recibimos tu solicitud. Te contactaremos a la brevedad.")
	r.Session().Flash("lead_kind", form.Kind)
	return web.Redirect("/#solicitud")
}
