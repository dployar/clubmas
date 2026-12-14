package unit_test

import (
	"testing"

	"app/services/billing"
)

func baseTerms() billing.Terms {
	return billing.Terms{
		PlanID:                1,
		MinimumFee:            150000,
		IncludedMembers:       15,
		PricePerMember:        10000,
		AnnualDiscountPercent: 10,
		ProtectionMonths:      12,
		Currency:              "PYG",
	}
}

func programs(count int) []billing.ProgramCount {
	return []billing.ProgramCount{{ProgramID: 7, Kind: "employees", Members: count}}
}

func TestCalculateAppliesTheBaseRate(t *testing.T) {
	amount := billing.Calculate(baseTerms(), programs(20), false)

	if amount.Members != 20 {
		t.Fatalf("miembros = %d, se esperaban 20", amount.Members)
	}
	if amount.Subtotal != 200000 || amount.Total != 200000 {
		t.Fatalf("subtotal = %d, total = %d; se esperaba 200000", amount.Subtotal, amount.Total)
	}
	if len(amount.Lines) != 2 {
		t.Fatalf("líneas = %d, se esperaban mínimo y programa", len(amount.Lines))
	}

	minimum := amount.Lines[0]
	if minimum.Kind != billing.LineKindMinimum || minimum.Subtotal != 150000 {
		t.Fatalf("línea mínima inesperada: %+v", minimum)
	}

	members := amount.Lines[1]
	if members.Kind != "employees" || members.BillableMembers != 5 || members.Subtotal != 50000 {
		t.Fatalf("línea de programa inesperada: %+v", members)
	}
	if members.ProgramID == nil || *members.ProgramID != 7 {
		t.Fatalf("la línea debe referenciar el programa: %+v", members)
	}
}

func TestCalculateRespectsTheIncludedMembers(t *testing.T) {
	cases := []struct {
		members  int
		expected int64
	}{
		{5, 150000},
		{15, 150000},
		{20, 200000},
		{100, 1000000},
	}

	for _, test := range cases {
		amount := billing.Calculate(baseTerms(), programs(test.members), false)
		if amount.Total != test.expected {
			t.Fatalf("%d miembros: total = %d, se esperaba %d", test.members, amount.Total, test.expected)
		}
	}
}

func TestCalculateChargesTheMinimumOncePerOrganization(t *testing.T) {
	amount := billing.Calculate(baseTerms(), []billing.ProgramCount{
		{ProgramID: 1, Kind: "employees", Members: 2},
		{ProgramID: 2, Kind: "customers", Members: 3},
	}, false)

	if amount.Total != 150000 {
		t.Fatalf("total = %d, se esperaba un único mínimo de 150000", amount.Total)
	}

	minimumLines := 0
	for _, line := range amount.Lines {
		if line.Kind == billing.LineKindMinimum {
			minimumLines++
		}
	}
	if minimumLines != 1 {
		t.Fatalf("líneas mínimas = %d, se esperaba 1", minimumLines)
	}
}

func TestCalculateNeverReturnsNegativeTotals(t *testing.T) {
	terms := baseTerms()
	terms.MinimumFee = 0
	terms.PricePerMember = 0

	amount := billing.Calculate(terms, programs(0), true)
	if amount.Total < 0 {
		t.Fatalf("total negativo: %d", amount.Total)
	}
}
