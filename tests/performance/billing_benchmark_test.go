package performance_test

import (
	"testing"
	"time"

	"app/services/billing"
)

// TestCalculateHandlesFiveThousandMembersWithinTheTarget mide el cálculo puro
// para 5.000 colaboradores (SC-006: menos de 500 ms).
func TestCalculateHandlesFiveThousandMembersWithinTheTarget(t *testing.T) {
	terms := billing.DefaultTerms()
	programs := make([]billing.ProgramCount, 0, 10)
	for i := range 10 {
		programs = append(programs, billing.ProgramCount{
			ProgramID: int64(i + 1),
			Kind:      "employees",
			Members:   500,
		})
	}

	started := time.Now()
	amount := billing.Calculate(terms, programs, false)
	elapsed := time.Since(started)

	if amount.Members != 5000 {
		t.Fatalf("miembros = %d, se esperaban 5000", amount.Members)
	}
	if amount.Total != 150000+int64(5000-15)*10000 {
		t.Fatalf("importe inesperado: %d", amount.Total)
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("el cálculo tardó %v, se esperaba menos de 500 ms", elapsed)
	}
}

func BenchmarkCalculateFiveThousandMembers(b *testing.B) {
	terms := billing.DefaultTerms()
	programs := make([]billing.ProgramCount, 0, 10)
	for i := range 10 {
		programs = append(programs, billing.ProgramCount{
			ProgramID: int64(i + 1),
			Kind:      "employees",
			Members:   500,
		})
	}

	b.ResetTimer()
	for b.Loop() {
		billing.Calculate(terms, programs, false)
	}
}
