package admin

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	pagehelpers "app/services/pagination"
	"app/services/tenancy"
)

type RejectLead struct {
	Reason string `json:"reason"`
}

func (f *RejectLead) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(500)))
}

type UpdateLeadStatus struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

var leadWorkflowStatuses = []string{
	models.LeadNew,
	models.LeadContacted,
	models.LeadQualified,
	models.LeadDemoScheduled,
	models.LeadDiscarded,
}

func (f *UpdateLeadStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(leadWorkflowStatuses...)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

type leadApproval struct {
	Lead         models.CommercialLead
	Organization *models.Organization
	Invitation   *models.Invitation
	Merchant     *models.Merchant
}

// LeadsIndex lista las solicitudes comerciales.
func LeadsIndex(r *web.Request) *web.Response {
	page := pagehelpers.Page(r, 0, r.URL.Query().Get("cursor"))

	rowPage, err := model.Query[models.CommercialLead]().
		Select("id", "created_at").
		OrderByDesc("created_at").
		OrderByDesc("id").
		CursorPaginate[pagehelpers.IDRow](r, page)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(rowPage.Items()))
	for _, row := range rowPage.Items() {
		ids = append(ids, row.ID)
	}

	leads := []models.CommercialLead{}
	if len(ids) > 0 {
		loaded, err := model.Query[models.CommercialLead]().WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		byID := make(map[int64]models.CommercialLead, len(loaded))
		for _, lead := range loaded {
			byID[lead.ID] = lead
		}
		for _, id := range ids {
			if lead, ok := byID[id]; ok {
				leads = append(leads, lead)
			}
		}
	}

	return inertia.Render("Admin/Leads", inertia.Props{
		"leads":           leads,
		"next_cursor":     pagehelpers.CursorOf(rowPage.NextCursor()),
		"previous_cursor": pagehelpers.CursorOf(rowPage.PreviousCursor()),
		"per_page":        rowPage.PerPage(),
	})
}

// LeadsApprove registra la empresa o comercio e invita al responsable.
func LeadsApprove(r *web.Request) *web.Response {
	lead, err := model.FromRoute[models.CommercialLead](r, "lead")
	if err != nil {
		return web.Fail(err)
	}

	admin := models.CurrentUser(r.Context())
	var approval leadApproval

	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.CommercialLead]().WhereEq("id", lead.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if !locked.IsPending() {
			return web.Errorf(http.StatusConflict, "la solicitud ya fue revisada")
		}

		now := date.Now(ctx)
		values := db.Values{
			"status":      models.LeadApproved,
			"reviewed_by": admin.ID,
			"reviewed_at": now,
		}

		if locked.Kind == models.LeadMerchant {
			merchant := models.Merchant{
				Name:        locked.TradeName,
				Slug:        slugify(locked.TradeName) + "-" + str.Random(4),
				Description: "Comercio incorporado desde una solicitud comercial.",
				Status:      models.MerchantActive,
			}
			if locked.ContactName != "" {
				merchant.ContactEmail = &locked.Email
			}
			if err := model.Create(ctx, &merchant); err != nil {
				return err
			}
			approval.Merchant = &merchant
			approval.Lead = locked
		} else {
			organization := models.Organization{
				Kind:            models.OrganizationCompany,
				TradeName:       locked.TradeName,
				LegalName:       locked.LegalName,
				TaxID:           locked.TaxID,
				ContactName:     locked.ContactName,
				Email:           locked.Email,
				Phone:           locked.Phone,
				Status:          models.OrganizationPending,
				EnrollmentToken: str.Random(32),
			}
			organization.ApproximateBeneficiaries = locked.ApproximateBeneficiaries
			if err := model.Create(ctx, &organization); err != nil {
				return err
			}

			program := models.BenefitProgram{
				OrganizationID: organization.ID,
				Kind:           programKind(locked.ProgramKind),
				Name:           "Programa principal",
			}
			if err := model.Create(ctx, &program); err != nil {
				return err
			}

			role := "org_admin"
			invitation := models.Invitation{
				OrganizationID:   organization.ID,
				BenefitProgramID: program.ID,
				Email:            locked.Email,
				Token:            str.Random(48),
				InvitedBy:        admin.ID,
				ExpiresAt:        now.Add(7 * 24 * time.Hour),
				Role:             &role,
			}
			if err := model.Create(ctx, &invitation); err != nil {
				return err
			}

			values["organization_id"] = organization.ID
			approval.Organization = &organization
			approval.Invitation = &invitation
			approval.Lead = locked
		}

		if err := model.Update(ctx, &locked, values); err != nil {
			return err
		}
		approval.Lead = locked

		return tenancy.Write(ctx, &admin.ID, "commercial_lead.approved", "commercial_lead", locked.ID, map[string]any{
			"kind": locked.Kind,
		}, r.IP())
	})
	if err != nil {
		return web.Fail(err)
	}

	recipient := mail.Address{Name: approval.Lead.ContactName, Email: approval.Lead.Email}
	if approval.Invitation != nil {
		link, err := urls.Route(r, "register.invitation", "token", approval.Invitation.Token)
		if err != nil {
			return web.Fail(err)
		}
		if err := mail.To(recipient).Queue(r, mails.BusinessAffiliation{
			Name:      approval.Lead.ContactName,
			TradeName: approval.Lead.TradeName,
			URL:       link,
		}); err != nil {
			return web.Fail(err)
		}
	} else if approval.Merchant != nil {
		if err := mail.To(recipient).Queue(r, mails.MerchantOnboarding{
			Name:         approval.Lead.ContactName,
			MerchantName: approval.Merchant.Name,
			URL:          "/login",
		}); err != nil {
			return web.Fail(err)
		}
	}

	r.Session().Flash("status", "Solicitud aprobada.")
	return web.RedirectRoute("admin.leads.index")
}

// LeadsStatus mueve una solicitud dentro del seguimiento comercial sin
// otorgar todavía la conversión a organización o comercio.
func LeadsStatus(r *web.Request) *web.Response {
	lead, err := model.FromRoute[models.CommercialLead](r, "lead")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateLeadStatus]()
	if err != nil {
		return web.Fail(err)
	}

	admin := models.CurrentUser(r.Context())
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.CommercialLead]().WhereEq("id", lead.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if !locked.IsPending() {
			return web.Errorf(http.StatusConflict, "la solicitud ya fue revisada")
		}
		previous := locked.Status
		if err := model.Update(ctx, &locked, db.Values{"status": form.Status}); err != nil {
			return err
		}

		return tenancy.Write(ctx, &admin.ID, "commercial_lead.status_changed", "commercial_lead", locked.ID, map[string]any{
			"from": previous,
			"to":   form.Status,
			"note": strings.TrimSpace(form.Note),
		}, r.IP())
	})
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Estado comercial actualizado.")
	return web.RedirectRoute("admin.leads.index")
}

// LeadsReject rechaza una solicitud con un motivo.
func LeadsReject(r *web.Request) *web.Response {
	lead, err := model.FromRoute[models.CommercialLead](r, "lead")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RejectLead]()
	if err != nil {
		return web.Fail(err)
	}

	admin := models.CurrentUser(r.Context())
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.CommercialLead]().WhereEq("id", lead.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if !locked.IsPending() {
			return web.Errorf(http.StatusConflict, "la solicitud ya fue revisada")
		}

		if err := model.Update(ctx, &locked, db.Values{
			"status":           models.LeadRejected,
			"reviewed_by":      admin.ID,
			"reviewed_at":      date.Now(ctx),
			"rejection_reason": form.Reason,
		}); err != nil {
			return err
		}

		return tenancy.Write(ctx, &admin.ID, "commercial_lead.rejected", "commercial_lead", locked.ID, nil, r.IP())
	})
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Solicitud rechazada.")
	return web.RedirectRoute("admin.leads.index")
}

func programKind(kind *string) string {
	if kind == nil {
		return models.ProgramEmployees
	}

	switch *kind {
	case models.ProgramEmployees, models.ProgramCustomers, models.ProgramPartners:
		return *kind
	default:
		return models.ProgramEmployees
	}
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer(" ", "-", "á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n")
	value = replacer.Replace(value)

	var slug strings.Builder
	for _, char := range value {
		if char == '-' || (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
			slug.WriteRune(char)
		}
	}

	return strings.Trim(slug.String(), "-")
}
