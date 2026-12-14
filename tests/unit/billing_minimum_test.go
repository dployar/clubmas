package unit_test

import (
	"testing"

	"app/services/billing"
)

func TestMinimumCoversSmallOrganizations(t *testing.T) {
	terms := baseTerms()

	for _, members := range []int{0, 1, 5, 15} {
		amount := billing.Calculate(terms, programs(members), false)
		if amount.Total != terms.MinimumFee {
			t.Fatalf("%d miembros: total = %d, se esperaba el mínimo %d", members, amount.Total, terms.MinimumFee)
		}
	}
}

func TestExtraMembersAreBilledPerAdditionalMember(t *testing.T) {
	terms := baseTerms()

	amount := billing.Calculate(terms, programs(100), false)
	expected := terms.MinimumFee + int64(100-terms.IncludedMembers)*terms.PricePerMember

	if amount.Total != expected {
		t.Fatalf("total = %d, se esperaba %d", amount.Total, expected)
	}
}

func TestAnnualDiscountRoundsDownToWholeGuaranies(t *testing.T) {
	terms := baseTerms()
	terms.AnnualDiscountPercent = 13
	terms.MinimumFee = 150001
	terms.IncludedMembers = 0
	terms.PricePerMember = 0

	amount := billing.Calculate(terms, programs(0), true)
	// 150001 × 13 / 100 = 19500.13 → 19500 truncado.
	if amount.Discount != 19500 {
		t.Fatalf("descuento = %d, se esperaba 19500", amount.Discount)
	}
	if amount.Total != 150001-19500 {
		t.Fatalf("total = %d, se esperaba %d", amount.Total, 150001-19500)
	}
}

func TestZeroMemberProgramsDoNotAddCharges(t *testing.T) {
	amount := billing.Calculate(baseTerms(), []billing.ProgramCount{
		{ProgramID: 1, Kind: "employees", Members: 0},
		{ProgramID: 2, Kind: "customers", Members: 0},
	}, false)

	if amount.Total != 150000 {
		t.Fatalf("total = %d, se esperaba 150000", amount.Total)
	}
	if len(amount.Lines) != 1 {
		t.Fatalf("líneas = %d, se esperaba solo el mínimo", len(amount.Lines))
	}
}
