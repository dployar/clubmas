package billing

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrInvalidPayment    = errors.New("pago inválido")
	ErrDuplicatePayment  = errors.New("pago duplicado: ya existe un pago con esa referencia para el comprobante")
	ErrPaymentNotFound   = errors.New("pago no encontrado")
	ErrPaymentState      = errors.New("estado de pago no permite la operación")
	ErrInvalidAdjustment = errors.New("ajuste de facturación inválido")
)

type PaymentInput struct {
	Amount         int64
	PaidOn         time.Time
	Method         string
	Reference      *string
	ReceiptPath    *string
	IdempotencyKey *string
}

func normalizeOptional(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	value := *s
	return &value
}

// RecordPayment registra un pago manual de forma idempotente y rechaza
// referencias duplicadas no reversadas.
func RecordPayment(ctx context.Context, recordID int64, input PaymentInput, actor *models.User, at time.Time, ip string) (*models.Payment, error) {
	if input.Amount <= 0 || input.PaidOn.IsZero() {
		return nil, ErrInvalidPayment
	}
	if input.Method != models.PaymentTransfer && input.Method != models.PaymentCash && input.Method != models.PaymentOther {
		return nil, ErrInvalidPayment
	}
	var payment *models.Payment
	err := db.Transaction(ctx, func(tx context.Context) error {
		record, err := model.Query[models.BillingRecord]().WhereEq("id", recordID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		if record.Status == models.BillingRecordPendingReview {
			return ErrPaymentState
		}
		if input.IdempotencyKey != nil && *input.IdempotencyKey != "" {
			if existing, err := model.Query[models.Payment]().WhereEq("idempotency_key", *input.IdempotencyKey).First(tx); err == nil {
				payment = &existing
				return nil
			} else if !db.IsNotFound(err) {
				return err
			}
		}
		reference := normalizeOptional(input.Reference)
		if reference != nil {
			if _, err := model.Query[models.Payment]().
				WhereEq("billing_record_id", record.ID).
				WhereEq("reference", *reference).
				WhereNe("status", models.PaymentStatusReversed).
				First(tx); err == nil {
				return ErrDuplicatePayment
			} else if !db.IsNotFound(err) {
				return err
			}
		}
		if actor == nil {
			return ErrInvalidPayment
		}
		created := models.Payment{
			BillingRecordID: record.ID,
			Amount:          input.Amount,
			PaidOn:          input.PaidOn,
			Method:          input.Method,
			Reference:       reference,
			ReceiptPath:     normalizeOptional(input.ReceiptPath),
			RegisteredBy:    actor.ID,
			IdempotencyKey:  normalizeOptional(input.IdempotencyKey),
			Status:          models.PaymentStatusRegistered,
		}
		if err := model.Create(tx, &created); err != nil {
			if db.IsUniqueViolation(err) {
				if input.IdempotencyKey != nil {
					if existing, findErr := model.Query[models.Payment]().WhereEq("idempotency_key", *input.IdempotencyKey).First(tx); findErr == nil {
						payment = &existing
						return nil
					}
				}
				return ErrDuplicatePayment
			}
			return err
		}
		payment = &created
		return audit(tx, actor, "billing.payment.recorded", record.ID, ip)
	})
	if err != nil {
		return nil, err
	}
	return payment, nil
}

// ReconcilePayment marca un pago como conciliado y deja trazabilidad.
func ReconcilePayment(ctx context.Context, paymentID int64, actor *models.User, at time.Time, ip string) (*models.Payment, error) {
	var payment *models.Payment
	err := db.Transaction(ctx, func(tx context.Context) error {
		p, err := model.Query[models.Payment]().WhereEq("id", paymentID).LockForUpdate().First(tx)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrPaymentNotFound
			}
			return err
		}
		if p.Status == models.PaymentStatusReversed {
			return ErrPaymentState
		}
		if p.Status == models.PaymentStatusReconciled {
			payment = &p
			return nil
		}
		if actor == nil {
			return ErrInvalidPayment
		}
		if err := model.Update(tx, &p, db.Values{
			"status":        models.PaymentStatusReconciled,
			"reconciled_by": actor.ID,
			"reconciled_at": at,
		}); err != nil {
			return err
		}
		p.Status = models.PaymentStatusReconciled
		p.ReconciledBy = &actor.ID
		p.ReconciledAt = &at
		payment = &p
		if err := recordPaymentLifecycleEvent(tx, p.BillingRecordID, models.LifecyclePaymentReconciled, actor, at, p.ID); err != nil {
			return err
		}
		return audit(tx, actor, "billing.payment.reconciled", p.BillingRecordID, ip)
	})
	if err != nil {
		return nil, err
	}
	return payment, nil
}

// ReversePayment revierte un pago sin eliminarlo.
func ReversePayment(ctx context.Context, paymentID int64, actor *models.User, reason string, at time.Time, ip string) (*models.Payment, error) {
	var payment *models.Payment
	err := db.Transaction(ctx, func(tx context.Context) error {
		p, err := model.Query[models.Payment]().WhereEq("id", paymentID).LockForUpdate().First(tx)
		if err != nil {
			if db.IsNotFound(err) {
				return ErrPaymentNotFound
			}
			return err
		}
		if p.Status == models.PaymentStatusReversed {
			payment = &p
			return nil
		}
		if actor == nil {
			return ErrInvalidPayment
		}
		reasonPtr := optionalString(reason)
		if err := model.Update(tx, &p, db.Values{
			"status":          models.PaymentStatusReversed,
			"reversed_at":     at,
			"reversal_reason": reasonPtr,
		}); err != nil {
			return err
		}
		p.Status = models.PaymentStatusReversed
		p.ReversedAt = &at
		p.ReversalReason = reasonPtr
		payment = &p
		return audit(tx, actor, "billing.payment.reversed", p.BillingRecordID, ip)
	})
	if err != nil {
		return nil, err
	}
	return payment, nil
}

type AdjustmentInput struct {
	BillingRecordID int64
	Kind            string
	NetAmount       int64
	TaxAmount       int64
	TotalAmount     int64
	Reason          string
	IdempotencyKey  *string
}

// CreateAdjustment crea un ajuste inmutable; nunca reescribe un registro cerrado.
func CreateAdjustment(ctx context.Context, input AdjustmentInput, actor *models.User, at time.Time, ip string) (*models.BillingAdjustment, error) {
	if input.Kind != models.AdjustmentCredit && input.Kind != models.AdjustmentDebit && input.Kind != models.AdjustmentCorrection {
		return nil, ErrInvalidAdjustment
	}
	if input.NetAmount < 0 || input.TaxAmount < 0 || input.TotalAmount < 0 || input.TotalAmount != input.NetAmount+input.TaxAmount || input.Reason == "" || actor == nil {
		return nil, ErrInvalidAdjustment
	}
	var adjustment *models.BillingAdjustment
	err := db.Transaction(ctx, func(tx context.Context) error {
		record, err := model.Query[models.BillingRecord]().WhereEq("id", input.BillingRecordID).LockForUpdate().First(tx)
		if err != nil {
			return err
		}
		if input.IdempotencyKey != nil && *input.IdempotencyKey != "" {
			if existing, err := model.Query[models.BillingAdjustment]().WhereEq("idempotency_key", *input.IdempotencyKey).First(tx); err == nil {
				adjustment = &existing
				return nil
			} else if !db.IsNotFound(err) {
				return err
			}
		}
		orgID, subscription, err := organizationForRecord(tx, record.ID)
		if err != nil {
			return err
		}
		created := models.BillingAdjustment{
			BillingRecordID: record.ID,
			OrganizationID:  orgID,
			Kind:            input.Kind,
			NetAmount:       input.NetAmount,
			TaxAmount:       input.TaxAmount,
			TotalAmount:     input.TotalAmount,
			Reason:          input.Reason,
			ApprovedBy:      actor.ID,
			IdempotencyKey:  normalizeOptional(input.IdempotencyKey),
		}
		if err := model.Create(tx, &created); err != nil {
			return err
		}
		adjustment = &created
		if err := recordLifecycleEvent(tx, &subscription, models.LifecycleAdjustmentCreated, actor, input.Reason, at, nil, input.IdempotencyKey, map[string]any{"adjustment_id": created.ID, "record_id": record.ID}); err != nil {
			return err
		}
		return audit(tx, actor, "billing.adjustment.created", record.ID, ip)
	})
	if err != nil {
		return nil, err
	}
	return adjustment, nil
}

func organizationForRecord(ctx context.Context, recordID int64) (int64, models.Subscription, error) {
	record, err := model.Query[models.BillingRecord]().Find(ctx, recordID)
	if err != nil {
		return 0, models.Subscription{}, err
	}
	period, err := model.Query[models.BillingPeriod]().Find(ctx, record.BillingPeriodID)
	if err != nil {
		return 0, models.Subscription{}, err
	}
	subscription, err := model.Query[models.Subscription]().Find(ctx, period.SubscriptionID)
	if err != nil {
		return 0, models.Subscription{}, err
	}
	return subscription.OrganizationID, subscription, nil
}

func recordPaymentLifecycleEvent(ctx context.Context, recordID int64, eventType string, actor *models.User, at time.Time, paymentID int64) error {
	orgID, subscription, err := organizationForRecord(ctx, recordID)
	if err != nil {
		return err
	}
	_ = orgID
	key := "payment:" + eventType + ":" + itoa(paymentID)
	return recordLifecycleEvent(ctx, &subscription, eventType, actor, "", at, nil, &key, map[string]any{"payment_id": paymentID})
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [32]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
