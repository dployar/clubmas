package unit_test

import (
	"testing"

	"app/services/site"
)

func TestPricingMinimumIncludesFifteenCollaborators(t *testing.T) {
	pricing := site.CommercialPricing()

	quote, err := pricing.Calculate(15, false)
	if err != nil {
		t.Fatal(err)
	}
	if quote.Subtotal != 150_000 || quote.VAT != 15_000 || quote.Total != 165_000 {
		t.Errorf("quote(15) = %+v", quote)
	}
}

func TestPricingChargesExtraCollaborators(t *testing.T) {
	pricing := site.CommercialPricing()

	quote, err := pricing.Calculate(20, false)
	if err != nil {
		t.Fatal(err)
	}
	if quote.MonthlySubtotal != 200_000 || quote.VAT != 20_000 || quote.Total != 220_000 {
		t.Errorf("quote(20) = %+v", quote)
	}
}

func TestPricingAnnualDiscount(t *testing.T) {
	pricing := site.CommercialPricing()

	monthly, err := pricing.Calculate(20, false)
	if err != nil {
		t.Fatal(err)
	}
	annual, err := pricing.Calculate(20, true)
	if err != nil {
		t.Fatal(err)
	}

	gross := monthly.Subtotal * 12
	if annual.AnnualSaving != gross*10/100 {
		t.Errorf("ahorro = %d, se esperaba %d", annual.AnnualSaving, gross*10/100)
	}
	if annual.Subtotal != gross-annual.AnnualSaving {
		t.Errorf("subtotal anual = %d", annual.Subtotal)
	}
	if annual.VAT != annual.Subtotal/10 || annual.Total != annual.Subtotal+annual.VAT {
		t.Errorf("IVA/total anual = %+v", annual)
	}
}

func TestPricingRejectsOutOfRange(t *testing.T) {
	pricing := site.CommercialPricing()

	for _, collaborators := range []int{-1, 0, site.MaxCalculatorCollaborators + 1} {
		if _, err := pricing.Calculate(collaborators, false); err == nil {
			t.Errorf("Calculate(%d) debía fallar", collaborators)
		}
	}
}

func TestFormatGuaranies(t *testing.T) {
	cases := map[int64]string{
		0:         "0",
		150_000:   "150.000",
		10_000:    "10.000",
		1_234_567: "1.234.567",
		-1_500:    "-1.500",
	}

	for amount, want := range cases {
		if got := site.FormatGuaranies(amount); got != want {
			t.Errorf("FormatGuaranies(%d) = %q, se esperaba %q", amount, got, want)
		}
	}
}
