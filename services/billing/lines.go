package billing

const (
	// LineKindMinimum es la línea con el mínimo mensual de la organización.
	LineKindMinimum = "minimum"
	// LineKindMembers es la línea de colaboradores adicionales cuando el programa
	// no define un tipo propio.
	LineKindMembers = "members"
)

// LineKindForProgram deriva el tipo de línea de un programa de beneficios.
func LineKindForProgram(kind string) string {
	if kind == "" {
		return LineKindMembers
	}

	return kind
}
