package billing

import (
	"sort"

	"app/models"
)

// ProgramCount resume los colaboradores facturables de un programa de beneficios.
type ProgramCount struct {
	ProgramID int64
	Kind      string
	Members   int
	// PricePerMember permite una tarifa particular por tipo de programa.
	// Cuando es 0 se usa la tarifa de las condiciones de la organización.
	PricePerMember int64
}

// Line es una línea del cálculo antes de persistirse.
type Line struct {
	Kind            string
	ProgramID       *int64
	BillableMembers int
	PricePerMember  int64
	Subtotal        int64
}

// Amount es el resultado completo de un cálculo de facturación.
type Amount struct {
	Lines      []Line
	Members    int
	Subtotal   int64
	Discount   int64
	Total      int64
	Net        int64
	Tax        int64
	Payable    int64
	Months     int
	TaxRate    int64
	AnnualPaid bool
}

// Calculate aplica las condiciones comerciales a los colaboradores facturables.
// Es una función pura: no consulta la base ni depende del reloj.
//
// El mínimo se aplica una sola vez por organización. Los colaboradores incluidos
// se consumen en orden determinista (tipo de programa y luego identificador),
// y solo el excedente se cobra por programa. El descuento anual usa aritmética
// entera y trunca hacia abajo.
func Calculate(terms Terms, programs []ProgramCount, annualPaid bool) Amount {
	return CalculatePeriod(terms, programs, annualPaid, 1, 0)
}

// CalculatePeriod calcula meses contractuales completos (1 mensual, 12 anual)
// y separa neto, IVA y total. La aritmética es entera y trunca hacia abajo.
func CalculatePeriod(terms Terms, programs []ProgramCount, annualPaid bool, months int, taxRate int64) Amount {
	if months < 1 {
		months = 1
	}
	ordered := make([]ProgramCount, len(programs))
	copy(ordered, programs)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Kind != ordered[j].Kind {
			return ordered[i].Kind < ordered[j].Kind
		}
		return ordered[i].ProgramID < ordered[j].ProgramID
	})

	members := 0
	for _, program := range ordered {
		members += program.Members
	}

	included := max(terms.IncludedMembers, 0)
	remaining := included

	covered := min(members, included)
	lines := []Line{{
		Kind:            LineKindMinimum,
		BillableMembers: covered,
		PricePerMember:  terms.MinimumFee,
		Subtotal:        terms.MinimumFee * int64(months),
	}}

	extra := int64(0)
	for i := range ordered {
		program := ordered[i]
		programMembers := max(program.Members, 0)

		free := min(programMembers, remaining)
		remaining -= free
		excess := programMembers - free
		if excess == 0 {
			continue
		}

		price := program.PricePerMember
		if price == 0 {
			price = terms.PricePerMember
		}
		programID := program.ProgramID
		subtotal := int64(excess) * price * int64(months)
		extra += subtotal
		lines = append(lines, Line{
			Kind:            LineKindForProgram(program.Kind),
			ProgramID:       &programID,
			BillableMembers: excess,
			PricePerMember:  price,
			Subtotal:        subtotal,
		})
	}

	subtotal := terms.MinimumFee*int64(months) + extra
	discount := int64(0)
	if annualPaid {
		discount = subtotal * int64(terms.AnnualDiscountPercent) / 100
	}

	net := subtotal - discount
	if net < 0 {
		net = 0
	}
	if taxRate < 0 {
		taxRate = 0
	}
	tax := net * taxRate / 100
	payable := net + tax

	return Amount{
		Lines:      lines,
		Members:    members,
		Subtotal:   subtotal,
		Discount:   discount,
		Total:      net,
		Net:        net,
		Tax:        tax,
		Payable:    payable,
		Months:     months,
		TaxRate:    taxRate,
		AnnualPaid: annualPaid,
	}
}

// BillingLineItems convierte las líneas calculadas al formato persistido.
func (a Amount) BillingLineItems() models.BillingLineItems {
	items := make(models.BillingLineItems, 0, len(a.Lines))
	for _, line := range a.Lines {
		items = append(items, models.BillingLineItem{
			BenefitProgramID: line.ProgramID,
			Kind:             line.Kind,
			BillableMembers:  line.BillableMembers,
			PricePerMember:   line.PricePerMember,
			Subtotal:         line.Subtotal,
		})
	}

	return items
}
