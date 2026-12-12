package organization

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/billing"
	"app/services/reports"
	"app/services/tenancy"
)

// Reports muestra los informes agregados de la institución por período.
func Reports(r *web.Request) *web.Response {
	organization, err := tenancy.CurrentOrganization(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOrganization(organization)); err != nil {
		return web.Fail(err)
	}

	from, to := reportPeriod(r)
	report, err := reports.Organization(r, organization.ID, from, to)
	if err != nil {
		return web.Fail(err)
	}

	// Importe estimado del piloto según la tarifa vigente.
	kind := ""
	if program, err := model.Query[models.BenefitProgram]().WhereEq("organization_id", organization.ID).OrderBy("id").First(r); err == nil {
		kind = program.Kind
	}
	if price, err := billing.PricePerMember(r, organization.ID, kind, date.Now(r)); err == nil {
		report.EstimatedAmount = int64(report.EnabledMembers) * price
	}

	return inertia.Render("Organization/Reports", inertia.Props{
		"organization": organization,
		"report":       report,
		"from":         from.Format("2006-01-02"),
		"to":           to.Format("2006-01-02"),
	})
}

func reportPeriod(r *web.Request) (time.Time, time.Time) {
	now := date.Now(r)
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	to := now

	if value := r.URL.Query().Get("from"); value != "" {
		if parsed, err := time.ParseInLocation("2006-01-02", value, now.Location()); err == nil {
			from = parsed
		}
	}
	if value := r.URL.Query().Get("to"); value != "" {
		if parsed, err := time.ParseInLocation("2006-01-02", value, now.Location()); err == nil {
			to = parsed.Add(24*time.Hour - time.Nanosecond)
		}
	}

	return from, to
}
