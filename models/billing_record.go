package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

const (
	// BillingRecordIssued es un registro cerrado con importe definitivo.
	BillingRecordIssued = "issued"
	// BillingRecordPendingReview espera la confirmación manual del administrador.
	BillingRecordPendingReview = "pending_review"

	// BillingStatusPending indica que el registro no tiene pagos.
	BillingStatusPending = "pending"
	// BillingStatusPartial indica que hay pagos por debajo del total.
	BillingStatusPartial = "partial"
	// BillingStatusPaid indica que la suma de pagos cubre el total.
	BillingStatusPaid = "paid"

	BillingRecordKindRegular          = "regular"
	BillingRecordKindAnnualComplement = "annual_complement"
	BillingRecordKindAdjustment       = "adjustment"

	FiscalNotApplicableInternal = "not_applicable_internal"
	FiscalPendingSIFEN          = "pending_sifen"
	FiscalIssued                = "issued"
)

// BillingLineItem es una línea de facturación de un programa.
type BillingLineItem struct {
	BenefitProgramID *int64 `json:"benefit_program_id"`
	Kind             string `json:"kind"`
	BillableMembers  int    `json:"billable_members"`
	PricePerMember   int64  `json:"price_per_member"`
	Subtotal         int64  `json:"subtotal"`
}

// BillingLineItems se guarda como JSONB en la base de datos.
type BillingLineItems []BillingLineItem

// Value serializa las líneas para la base de datos.
func (l BillingLineItems) Value() (driver.Value, error) {
	return json.Marshal(l)
}

// Scan deserializa las líneas desde la base de datos.
func (l *BillingLineItems) Scan(value any) error {
	if value == nil {
		*l = nil
		return nil
	}

	var raw []byte
	switch typed := value.(type) {
	case []byte:
		raw = typed
	case string:
		raw = []byte(typed)
	default:
		return fmt.Errorf("billing line items: tipo inesperado %T", value)
	}

	return json.Unmarshal(raw, l)
}

// Total suma los subtotales de las líneas.
func (l BillingLineItems) Total() int64 {
	var total int64
	for _, item := range l {
		total += item.Subtotal
	}

	return total
}

// Members suma las membresías facturables de las líneas.
func (l BillingLineItems) Members() int {
	var members int
	for _, item := range l {
		members += item.BillableMembers
	}

	return members
}

type BillingRecord struct {
	ID                   int64             `json:"id"`
	BillingPeriodID      int64             `json:"billing_period_id"`
	BillableMembers      int               `json:"billable_members"`
	PricePerMember       int64             `json:"price_per_member"`
	Amount               int64             `json:"amount"`
	NetAmount            int64             `json:"net_amount"`
	TaxAmount            int64             `json:"tax_amount"`
	TotalAmount          int64             `json:"total_amount"`
	Currency             string            `json:"currency" db:",default"`
	DiscountAmount       int64             `json:"discount_amount"`
	LineItems            *BillingLineItems `json:"line_items"`
	TermsSnapshot        *JSON             `json:"terms_snapshot"`
	RuleSnapshot         *JSON             `json:"rule_snapshot,omitempty"`
	RecordKind           string            `json:"record_kind" db:",default"`
	SourceRecordID       *int64            `json:"source_record_id,omitempty"`
	FiscalDocumentStatus string            `json:"fiscal_document_status" db:",default"`
	IdempotencyKey       *string           `json:"idempotency_key,omitempty"`
	DueOn                *time.Time        `json:"due_on,omitempty"`
	Status               string            `json:"status"`
	ConfirmedBy          *int64            `json:"confirmed_by"`
	ConfirmedAt          *time.Time        `json:"confirmed_at"`
	ReviewNote           *string           `json:"review_note"`
	IsInternal           bool              `json:"is_internal"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`

	BillingPeriod *BillingPeriod `json:"billing_period,omitzero" model:"belongs_to"`
	Payments      []Payment      `json:"payments,omitzero" model:"has_many"`
}

// PaidAmount suma los pagos no reversados.
func (r *BillingRecord) PaidAmount() int64 {
	var total int64
	for _, payment := range r.Payments {
		if payment.Status == PaymentStatusReversed {
			continue
		}
		total += payment.Amount
	}

	return total
}

// PaymentStatus deriva el estado de pago a partir de la suma de pagos.
func (r *BillingRecord) PaymentStatus() string {
	paid := r.PaidAmount()
	switch {
	case paid <= 0:
		return BillingStatusPending
	case paid >= r.Amount:
		return BillingStatusPaid
	default:
		return BillingStatusPartial
	}
}

// IsPendingReview indica si el registro espera confirmación manual.
func (r *BillingRecord) IsPendingReview() bool {
	return r.Status == BillingRecordPendingReview
}
