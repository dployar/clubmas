package unit_test

import (
	"testing"

	"app/services/billing"
)

func TestAnnualDiscountRequiresTheFullPayment(t *testing.T) {
	terms := baseTerms()

	unpaid := billing.Calculate(terms, programs(20), false)
	if unpaid.Discount != 0 || unpaid.Total != 200000 {
		t.Fatalf("sin pago no debe haber descuento: %+v", unpaid)
	}

	paid := billing.Calculate(terms, programs(20), true)
	if paid.Discount != 20000 {
		t.Fatalf("descuento = %d, se esperaba 20000", paid.Discount)
	}
	if paid.Total != 180000 {
		t.Fatalf("total = %d, se esperaba 180000", paid.Total)
	}
}

func TestAnnualDiscountUsesTheConfiguredPercentage(t *testing.T) {
	terms := baseTerms()
	terms.AnnualDiscountPercent = 25

	amount := billing.Calculate(terms, programs(20), true)
	if amount.Total != 150000 {
		t.Fatalf("total = %d, se esperaba 150000", amount.Total)
	}
}
