package site

import (
	"errors"
	"strconv"
	"strings"
)

// Condiciones comerciales aprobadas. Es la única fuente de verdad para las
// plantillas y la calculadora (que las recibe como atributos data-*).
const (
	DefaultMinimumMonthly        int64 = 150_000
	DefaultIncludedCollaborators       = 15
	DefaultExtraCollaborator     int64 = 10_000
	DefaultAnnualDiscountPercent       = 10
	// Tasa general de IVA en Paraguay; sujeta a revisión fiscal.
	DefaultVATPercent          = 10
	DefaultTrialDays           = 30
	MinCalculatorCollaborators = 1
	MaxCalculatorCollaborators = 1000
)

// ErrCollaboratorsOutOfRange indica un valor fuera de los límites de la calculadora.
var ErrCollaboratorsOutOfRange = errors.New("la cantidad de colaboradores está fuera de los límites de la calculadora")

// Pricing agrupa las condiciones comerciales vigentes.
type Pricing struct {
	MinimumMonthly        int64
	IncludedCollaborators int
	ExtraCollaborator     int64
	AnnualDiscountPercent int
	VATPercent            int
	TrialDays             int
	MinCollaborators      int
	MaxCollaborators      int
}

// CommercialPricing devuelve las condiciones aprobadas.
func CommercialPricing() Pricing {
	return Pricing{
		MinimumMonthly:        DefaultMinimumMonthly,
		IncludedCollaborators: DefaultIncludedCollaborators,
		ExtraCollaborator:     DefaultExtraCollaborator,
		AnnualDiscountPercent: DefaultAnnualDiscountPercent,
		VATPercent:            DefaultVATPercent,
		TrialDays:             DefaultTrialDays,
		MinCollaborators:      MinCalculatorCollaborators,
		MaxCollaborators:      MaxCalculatorCollaborators,
	}
}

// Quote es el resultado de la calculadora para una cantidad de colaboradores.
type Quote struct {
	Collaborators     int
	Annual            bool
	MonthlySubtotal   int64
	Subtotal          int64
	VAT               int64
	Total             int64
	AnnualSaving      int64
	MonthlyEquivalent int64
}

// Calculate aplica el mínimo, los colaboradores incluidos y el descuento anual.
// Los importes son enteros en guaraníes; el IVA se redondea al guaraní más cercano.
func (p Pricing) Calculate(collaborators int, annual bool) (Quote, error) {
	if collaborators < MinCalculatorCollaborators || collaborators > MaxCalculatorCollaborators {
		return Quote{}, ErrCollaboratorsOutOfRange
	}

	extra := collaborators - p.IncludedCollaborators
	if extra < 0 {
		extra = 0
	}
	monthly := p.MinimumMonthly + int64(extra)*p.ExtraCollaborator

	quote := Quote{Collaborators: collaborators, Annual: annual, MonthlySubtotal: monthly, Subtotal: monthly}
	if annual {
		gross := monthly * 12
		quote.AnnualSaving = gross * int64(p.AnnualDiscountPercent) / 100
		quote.Subtotal = gross - quote.AnnualSaving
	}
	quote.VAT = (quote.Subtotal*int64(p.VATPercent) + 50) / 100
	quote.Total = quote.Subtotal + quote.VAT
	quote.MonthlyEquivalent = (quote.Total + 6) / 12

	return quote, nil
}

// FormatGuaranies formatea un entero con separador de miles paraguayo.
func FormatGuaranies(amount int64) string {
	sign := ""
	if amount < 0 {
		sign = "-"
		amount = -amount
	}

	digits := strconv.FormatInt(amount, 10)
	var out strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out.WriteByte('.')
		}
		out.WriteRune(digit)
	}

	return sign + out.String()
}

// MinimumLabel, ExtraLabel e IncludedLabel alimentan las plantillas desde la
// misma fuente que la calculadora.
func (p Pricing) MinimumLabel() string   { return FormatGuaranies(p.MinimumMonthly) }
func (p Pricing) ExtraLabel() string     { return FormatGuaranies(p.ExtraCollaborator) }
func (p Pricing) IncludedLabel() string  { return strconv.Itoa(p.IncludedCollaborators) }
func (p Pricing) DiscountLabel() string  { return strconv.Itoa(p.AnnualDiscountPercent) }
func (p Pricing) TrialDaysLabel() string { return strconv.Itoa(p.TrialDays) }
func (p Pricing) VATLabel() string       { return strconv.Itoa(p.VATPercent) }
