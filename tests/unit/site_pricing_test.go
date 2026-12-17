package unit_test

import (
	"encoding/json"
	"os"
	"reflect"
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

func TestPricingAcrossApprovedRanges(t *testing.T) {
	pricing := site.CommercialPricing()
	cases := []struct {
		collaborators        int
		subtotal, vat, total int64
	}{
		{1, 150_000, 15_000, 165_000},
		{15, 150_000, 15_000, 165_000},
		{16, 160_000, 16_000, 176_000},
		{30, 300_000, 30_000, 330_000},
		{50, 500_000, 50_000, 550_000},
		{100, 1_000_000, 100_000, 1_100_000},
		{250, 2_500_000, 250_000, 2_750_000},
		{500, 5_000_000, 500_000, 5_500_000},
		{1000, 10_000_000, 1_000_000, 11_000_000},
	}

	for _, c := range cases {
		quote, err := pricing.Calculate(c.collaborators, false)
		if err != nil {
			t.Fatalf("Calculate(%d) error = %v", c.collaborators, err)
		}
		if quote.Subtotal != c.subtotal || quote.VAT != c.vat || quote.Total != c.total {
			t.Errorf("Calculate(%d) = {%d %d %d}, se esperaba {%d %d %d}",
				c.collaborators, quote.Subtotal, quote.VAT, quote.Total, c.subtotal, c.vat, c.total)
		}
	}
}

// TestPricingVectorsFixtureMatchesSource verifica que el fixture compartido con
// las pruebas E2E se genere desde la fuente de verdad de Go. Ejecutar con
// UPDATE_PRICING_FIXTURE=1 lo regenera tras un cambio intencional.
func TestPricingVectorsFixtureMatchesSource(t *testing.T) {
	type result struct {
		Subtotal int64 `json:"subtotal"`
		VAT      int64 `json:"vat"`
		Total    int64 `json:"total"`
		Saving   int64 `json:"saving"`
	}
	type vector struct {
		Collaborators int    `json:"collaborators"`
		Monthly       result `json:"monthly"`
		Annual        result `json:"annual"`
	}

	pricing := site.CommercialPricing()
	vectors := make([]vector, 0, 9)
	for _, collaborators := range []int{1, 15, 16, 30, 50, 100, 250, 500, 1000} {
		monthly, err := pricing.Calculate(collaborators, false)
		if err != nil {
			t.Fatal(err)
		}
		annual, err := pricing.Calculate(collaborators, true)
		if err != nil {
			t.Fatal(err)
		}
		vectors = append(vectors, vector{
			Collaborators: collaborators,
			Monthly:       result{monthly.Subtotal, monthly.VAT, monthly.Total, monthly.AnnualSaving},
			Annual:        result{annual.Subtotal, annual.VAT, annual.Total, annual.AnnualSaving},
		})
	}

	encoded, err := json.MarshalIndent(vectors, "", "    ")
	if err != nil {
		t.Fatal(err)
	}
	encoded = append(encoded, '\n')

	const fixturePath = "../../tests/fixtures/pricing-vectors.json"
	if os.Getenv("UPDATE_PRICING_FIXTURE") == "1" {
		if err := os.MkdirAll("../../tests/fixtures", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fixturePath, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	fixture, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("falta el fixture de paridad: %v (regenerar con UPDATE_PRICING_FIXTURE=1)", err)
	}

	var decoded []vector
	if err := json.Unmarshal(fixture, &decoded); err != nil {
		t.Fatalf("fixture inválido: %v", err)
	}
	var expected []vector
	if err := json.Unmarshal(encoded, &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, expected) {
		t.Fatal("tests/fixtures/pricing-vectors.json está desactualizado; regenerar con UPDATE_PRICING_FIXTURE=1")
	}
}
