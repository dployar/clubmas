package unit_test

import (
	"testing"

	"app/services/billing"
)

func TestMultipleProgramsShareIncludedMembers(t *testing.T) {
	amount := billing.Calculate(baseTerms(), []billing.ProgramCount{
		{ProgramID: 2, Kind: "customers", Members: 20, PricePerMember: 15000},
		{ProgramID: 1, Kind: "employees", Members: 2, PricePerMember: 10000},
	}, false)

	// Los incluidos se consumen primero en clientes (orden por tipo):
	// 15 de 20 → 5 × 15.000; los 2 empleados quedan como excedente → 2 × 10.000.
	if amount.Total != 150000+75000+20000 {
		t.Fatalf("total = %d, se esperaba 245000", amount.Total)
	}

	byKind := map[string]billing.Line{}
	for _, line := range amount.Lines {
		byKind[line.Kind] = line
	}

	if byKind["customers"].BillableMembers != 5 || byKind["customers"].Subtotal != 75000 {
		t.Fatalf("línea de clientes inesperada: %+v", byKind["customers"])
	}
	if byKind["employees"].BillableMembers != 2 || byKind["employees"].Subtotal != 20000 {
		t.Fatalf("línea de empleados inesperada: %+v", byKind["employees"])
	}
	if byKind[billing.LineKindMinimum].Subtotal != 150000 {
		t.Fatalf("mínimo inesperado: %+v", byKind[billing.LineKindMinimum])
	}
}

func TestProgramWithoutPriceFallsBackToTheOrganizationRate(t *testing.T) {
	amount := billing.Calculate(baseTerms(), []billing.ProgramCount{
		{ProgramID: 1, Kind: "employees", Members: 20},
	}, false)

	if amount.Lines[1].PricePerMember != baseTerms().PricePerMember {
		t.Fatalf("tarifa aplicada = %d, se esperaba la de la organización", amount.Lines[1].PricePerMember)
	}
}
