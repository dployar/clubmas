package billing

import (
	"encoding/json"
	"errors"
	"time"

	"app/models"
)

const (
	// InitialMinimumFee es el mínimo mensual inicial por organización.
	InitialMinimumFee int64 = 150000
	// InitialIncludedMembers son los colaboradores incluidos en el mínimo inicial.
	InitialIncludedMembers = 15
	// InitialPricePerMember es la tarifa inicial por colaborador adicional.
	InitialPricePerMember int64 = 10000
	// InitialAnnualDiscountPercent es el descuento inicial por pago anual anticipado.
	InitialAnnualDiscountPercent = 10
	// InitialProtectionMonths son los meses iniciales de protección de la tarifa.
	InitialProtectionMonths = 12
)

// ErrInvalidTerms indica condiciones comerciales inconsistentes.
var ErrInvalidTerms = errors.New("las condiciones comerciales no son válidas")

// Terms es el value object con las condiciones comerciales de una tarifa.
type Terms struct {
	PlanID                int64  `json:"plan_id"`
	MinimumFee            int64  `json:"minimum_fee"`
	IncludedMembers       int    `json:"included_members"`
	PricePerMember        int64  `json:"price_per_member"`
	AnnualDiscountPercent int    `json:"annual_discount_percent"`
	ProtectionMonths      int    `json:"protection_months"`
	Currency              string `json:"currency"`
}

// DefaultTerms devuelve la configuración comercial inicial, usada solo cuando
// no existe ninguna tarifa global configurada.
func DefaultTerms() Terms {
	return Terms{
		MinimumFee:            InitialMinimumFee,
		IncludedMembers:       InitialIncludedMembers,
		PricePerMember:        InitialPricePerMember,
		AnnualDiscountPercent: InitialAnnualDiscountPercent,
		ProtectionMonths:      InitialProtectionMonths,
		Currency:              models.PlanCurrencyPYG,
	}
}

// TermsFromPlan convierte una versión de tarifa en condiciones aplicables.
func TermsFromPlan(plan *models.PricingPlan) Terms {
	terms := Terms{
		PlanID:                plan.ID,
		MinimumFee:            plan.MinimumFee,
		IncludedMembers:       plan.IncludedMembers,
		PricePerMember:        plan.PricePerMember,
		AnnualDiscountPercent: plan.AnnualDiscountPercent,
		ProtectionMonths:      plan.ProtectionMonths,
		Currency:              plan.Currency,
	}
	if terms.Currency == "" {
		terms.Currency = models.PlanCurrencyPYG
	}

	return terms
}

// Validate comprueba los rangos exigidos por la especificación.
func (t Terms) Validate() error {
	switch {
	case t.MinimumFee < 0 || t.PricePerMember < 0 || t.IncludedMembers < 0:
		return ErrInvalidTerms
	case t.AnnualDiscountPercent < 10 || t.AnnualDiscountPercent > 100:
		return ErrInvalidTerms
	case t.ProtectionMonths < 12 || t.ProtectionMonths > 60:
		return ErrInvalidTerms
	case t.Currency != models.PlanCurrencyPYG:
		return ErrInvalidTerms
	}

	return nil
}

// Equal indica si dos versiones de condiciones son equivalentes.
func (t Terms) Equal(other Terms) bool {
	return t.PlanID == other.PlanID &&
		t.MinimumFee == other.MinimumFee &&
		t.IncludedMembers == other.IncludedMembers &&
		t.PricePerMember == other.PricePerMember &&
		t.AnnualDiscountPercent == other.AnnualDiscountPercent &&
		t.ProtectionMonths == other.ProtectionMonths &&
		t.Currency == other.Currency
}

// Snapshot serializa las condiciones para guardarlas en un registro inmutable.
func (t Terms) Snapshot() models.JSON {
	return models.JSON{
		"plan_id":                 t.PlanID,
		"minimum_fee":             t.MinimumFee,
		"included_members":        t.IncludedMembers,
		"price_per_member":        t.PricePerMember,
		"annual_discount_percent": t.AnnualDiscountPercent,
		"protection_months":       t.ProtectionMonths,
		"currency":                t.Currency,
	}
}

// TermsFromSnapshot reconstruye las condiciones guardadas en un snapshot.
func TermsFromSnapshot(snapshot models.JSON) (Terms, error) {
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return Terms{}, err
	}

	var terms Terms
	if err := json.Unmarshal(raw, &terms); err != nil {
		return Terms{}, err
	}

	return terms, nil
}

// ProtectsUntil devuelve el fin de la protección de las condiciones.
func (t Terms) ProtectsUntil(from time.Time) time.Time {
	return from.AddDate(0, t.ProtectionMonths, 0)
}
