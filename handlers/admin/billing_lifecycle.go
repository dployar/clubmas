package admin

import (
	"bytes"
	"errors"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/billing"
)

type BillingExportForm struct {
	OrganizationID int64  `json:"organization_id"`
	From           string `json:"from"`
	To             string `json:"to"`
	RecordKind     string `json:"record_kind"`
	FiscalStatus   string `json:"fiscal_document_status"`
}

func (f *BillingExportForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.OrganizationID, rule.Required, rule.Min(1)))
}

func BillingExportCreate(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil || !user.IsSuperadmin {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[BillingExportForm]()
	if err != nil {
		return web.Fail(err)
	}
	filter := billing.BillingExportFilter{OrganizationID: form.OrganizationID}
	if form.From != "" {
		value, err := time.Parse("2006-01-02", form.From)
		if err != nil {
			return web.Invalid("from", "Fecha inválida (AAAA-MM-DD).")
		}
		filter.From = &value
	}
	if form.To != "" {
		value, err := time.Parse("2006-01-02", form.To)
		if err != nil {
			return web.Invalid("to", "Fecha inválida (AAAA-MM-DD).")
		}
		value = value.Add(24*time.Hour - time.Nanosecond)
		filter.To = &value
	}
	if form.RecordKind != "" {
		filter.RecordKind = &form.RecordKind
	}
	if form.FiscalStatus != "" {
		filter.FiscalStatus = &form.FiscalStatus
	}
	export, token, err := billing.GenerateBillingExport(r.Context(), user.ID, filter, r.IP())
	if err != nil {
		return web.Abortf(billingErrorStatus(err), "%s", err.Error())
	}
	return web.JSON(map[string]any{
		"id":              export.ID,
		"organization_id": export.OrganizationID,
		"sha256":          export.SHA256,
		"row_count":       export.RowCount,
		"expires_at":      export.ExpiresAt,
		"download_token":  token,
	}).WithStatus(http.StatusCreated)
}

func BillingExportDownload(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil || !user.IsSuperadmin {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("export")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	payload, sha, err := billing.DownloadBillingExport(r.Context(), id, user.ID, r.URL.Query().Get("token"))
	if err != nil {
		return web.Abortf(billingErrorStatus(err), "%s", err.Error())
	}
	return web.Attachment("facturacion-interna.json", bytes.NewReader(payload)).
		WithHeader("X-Billing-Export-SHA256", sha)
}

type ReversalForm struct {
	Reason string `json:"reason"`
}

func (f *ReversalForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(255)))
}

func PaymentsReconcile(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())
	if _, err := billing.ReconcilePayment(r.Context(), payment.ID, user, date.Now(r), r.IP()); err != nil {
		return web.Abortf(billingErrorStatus(err), "%s", err.Error())
	}
	r.Session().Flash("status", "Pago conciliado.")
	return web.RedirectRoute("admin.billing")
}

func PaymentsReverse(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ReversalForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())
	if _, err := billing.ReversePayment(r.Context(), payment.ID, user, form.Reason, date.Now(r), r.IP()); err != nil {
		return web.Abortf(billingErrorStatus(err), "%s", err.Error())
	}
	r.Session().Flash("status", "Pago revertido.")
	return web.RedirectRoute("admin.billing")
}

type AdjustmentForm struct {
	Kind           string `json:"kind"`
	NetAmount      int64  `json:"net_amount"`
	TaxAmount      int64  `json:"tax_amount"`
	TotalAmount    int64  `json:"total_amount"`
	Reason         string `json:"reason"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (f *AdjustmentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.AdjustmentCredit, models.AdjustmentDebit, models.AdjustmentCorrection)),
		rule.Field(&f.NetAmount, rule.Required, rule.Min(0)),
		rule.Field(&f.TaxAmount, rule.Min(0)),
		rule.Field(&f.TotalAmount, rule.Required, rule.Min(0)),
		rule.Field(&f.Reason, rule.Required, rule.Max(255)),
	)
}

func AdjustmentsStore(r *web.Request) *web.Response {
	record, err := model.FromRoute[models.BillingRecord](r, "record")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AdjustmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())
	input := billing.AdjustmentInput{
		BillingRecordID: record.ID,
		Kind:            form.Kind,
		NetAmount:       form.NetAmount,
		TaxAmount:       form.TaxAmount,
		TotalAmount:     form.TotalAmount,
		Reason:          form.Reason,
	}
	if form.IdempotencyKey != "" {
		key := form.IdempotencyKey
		input.IdempotencyKey = &key
	}
	if _, err := billing.CreateAdjustment(r.Context(), input, user, date.Now(r), r.IP()); err != nil {
		return web.Abortf(billingErrorStatus(err), "%s", err.Error())
	}
	r.Session().Flash("status", "Ajuste registrado.")
	return web.RedirectRoute("admin.billing")
}

func BillingRulesIndex(r *web.Request) *web.Response {
	keys := []string{
		models.RuleBillingAnchor,
		models.RuleAdditionalChargeMode,
		models.RuleReplacementChargeMode,
		models.RuleAnnualAdditionalChargeMode,
		models.RuleTaxRatePercent,
		models.RuleOverdueNoticeDays,
		models.RuleOverdueSuspendDays,
	}
	now := date.Now(r)
	out := make([]map[string]any, 0, len(keys))
	for _, key := range keys {
		value, err := billing.ResolveRule(r.Context(), key, now)
		if err != nil {
			return web.Fail(err)
		}
		row := map[string]any{"rule_key": value.Key, "status": value.Status}
		if value.HasText {
			row["text_value"] = value.Text
		}
		if value.HasInt {
			row["integer_value"] = value.Integer
		}
		if value.HasBool {
			row["boolean_value"] = value.Boolean
		}
		out = append(out, row)
	}
	return web.JSON(out)
}

func billingErrorStatus(err error) int {
	switch {
	case errors.Is(err, billing.ErrBillingExportUnauthorized):
		return http.StatusForbidden
	case errors.Is(err, billing.ErrBillingExportUnavailable):
		return http.StatusNotFound
	case errors.Is(err, billing.ErrDuplicatePayment), errors.Is(err, billing.ErrPaymentState):
		return http.StatusConflict
	case errors.Is(err, billing.ErrInvalidPayment), errors.Is(err, billing.ErrInvalidAdjustment), errors.Is(err, billing.ErrRulePending):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}
