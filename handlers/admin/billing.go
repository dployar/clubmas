package admin

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type PaymentForm struct {
	Amount      int64  `json:"amount"`
	PaidOn      string `json:"paid_on"`
	Method      string `json:"method"`
	Reference   string `json:"reference"`
	ReceiptPath string `json:"receipt_path"`
}

func (f *PaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.PaidOn, rule.Required, rule.Date),
		rule.Field(&f.Method, rule.Required, rule.In(models.PaymentTransfer, models.PaymentCash, models.PaymentOther)),
		rule.Field(&f.Reference, rule.Max(255)),
		rule.Field(&f.ReceiptPath, rule.Max(255)),
	)
}

// BillingIndex lista los registros internos de facturación y sus pagos.
func BillingIndex(r *web.Request) *web.Response {
	records, err := model.Query[models.BillingRecord]().
		With("billing_period.subscription.organization", "payments").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Billing/Index", inertia.Props{"records": records})
}

// PaymentsStore registra un pago manual sobre un registro de facturación.
func PaymentsStore(r *web.Request) *web.Response {
	record, err := model.FromRoute[models.BillingRecord](r, "record")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PaymentForm]()
	if err != nil {
		return web.Fail(err)
	}

	paidOn, err := time.Parse("2006-01-02", form.PaidOn)
	if err != nil {
		return web.Invalid("paid_on", "Ingresá una fecha válida (AAAA-MM-DD).")
	}

	user := models.CurrentUser(r.Context())
	payment := models.Payment{
		BillingRecordID: record.ID,
		Amount:          form.Amount,
		PaidOn:          paidOn,
		Method:          form.Method,
		RegisteredBy:    user.ID,
	}
	if form.ReceiptPath != "" {
		payment.ReceiptPath = &form.ReceiptPath
	}
	if form.Reference != "" {
		payment.Reference = &form.Reference
	}

	if err := model.Create(r, &payment); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Pago registrado.")
	return web.RedirectRoute("admin.billing")
}

// ConfirmForm registra la confirmación manual de un cierre pendiente.
type ConfirmForm struct {
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

func (f *ConfirmForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(0)),
		rule.Field(&f.Note, rule.Max(500)),
	)
}

// BillingConfirm cierra manualmente un registro pendiente de revisión. El
// importe se reconstruye y confirma el administrador; nunca se toma del padrón
// actual.
func BillingConfirm(r *web.Request) *web.Response {
	record, err := model.FromRoute[models.BillingRecord](r, "record")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ConfirmForm]()
	if err != nil {
		return web.Fail(err)
	}

	if !record.IsPendingReview() {
		return web.Abort(http.StatusConflict)
	}

	period, err := model.Query[models.BillingPeriod]().Find(r.Context(), record.BillingPeriodID)
	if err != nil {
		return web.Fail(err)
	}
	if period.Status != models.BillingPeriodPendingReview {
		return web.Abort(http.StatusConflict)
	}

	user := models.CurrentUser(r.Context())
	now := date.Now(r)

	var note *string
	if form.Note != "" {
		note = &form.Note
	} else {
		note = record.ReviewNote
	}

	if err := db.Transaction(r.Context(), func(ctx context.Context) error {
		if err := model.Update(ctx, &record, db.Values{
			"amount":       form.Amount,
			"status":       models.BillingRecordIssued,
			"confirmed_by": user.ID,
			"confirmed_at": now,
			"review_note":  note,
		}); err != nil {
			return err
		}

		return model.Update(ctx, &period, db.Values{
			"status":    models.BillingPeriodClosed,
			"closed_at": now,
		})
	}); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Cierre confirmado.")
	return web.RedirectRoute("admin.billing")
}
