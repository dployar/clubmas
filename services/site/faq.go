package site

import "fmt"

// FAQEntry es una pregunta frecuente con su origen normativo.
type FAQEntry struct {
	ID             string
	Category       string
	Question       string
	Answer         string
	Visible        bool
	SchemaEligible bool
	Source         string
}

// FAQ devuelve la fuente única de preguntas frecuentes. La página visible y el
// JSON-LD FAQPage se generan desde esta misma lista.
func FAQ() []FAQEntry {
	pricing := CommercialPricing()
	return []FAQEntry{
		{
			ID:             "que-es-nonify",
			Category:       "Producto",
			Question:       "¿Qué es Nonify?",
			Answer:         "Nonify es una plataforma paraguaya de beneficios corporativos, fidelización y bienestar organizacional que conecta organizaciones, colaboradores y comercios aliados.",
			Visible:        true,
			SchemaEligible: true,
			Source:         "spec 017 / identidad",
		},
		{
			ID:       "cuanto-cuesta",
			Category: "Precios",
			Question: "¿Cuánto cuesta Nonify para una empresa?",
			Answer: fmt.Sprintf("El mínimo mensual es Gs. %s más IVA por organización, con hasta %d colaboradores habilitados, más Gs. %s más IVA por cada colaborador adicional. Se factura por colaborador habilitado y el pago anual anticipado tiene %d%% de descuento.",
				pricing.MinimumLabel(), pricing.IncludedCollaborators, pricing.ExtraLabel(), pricing.AnnualDiscountPercent),
			Visible:        true,
			SchemaEligible: true,
			Source:         "constitución VI",
		},
		{
			ID:             "prueba",
			Category:       "Precios",
			Question:       "¿Hay prueba gratuita?",
			Answer:         "Sí. Las empresas cuentan con 30 días de prueba gratuita antes de decidir la contratación.",
			Visible:        true,
			SchemaEligible: true,
			Source:         "constitución VI",
		},
		{
			ID:             "comercios",
			Category:       "Comercios",
			Question:       "¿Cómo se afilia un comercio?",
			Answer:         "El comercio interesado solicita la afiliación desde el sitio o el canal comercial. Durante el lanzamiento la afiliación es gratuita y no se cobran comisiones por canje. Cada comercio define y financia sus propios descuentos.",
			Visible:        true,
			SchemaEligible: true,
			Source:         "constitución VI",
		},
		{
			ID:             "colaboradores",
			Category:       "Acceso",
			Question:       "¿Cómo acceden los colaboradores a sus beneficios?",
			Answer:         "La organización invita o habilita a sus colaboradores. Cada persona accede con su cuenta, explora los beneficios disponibles y genera cupones digitales sin instalar una aplicación nativa.",
			Visible:        true,
			SchemaEligible: true,
			Source:         "constitución I",
		},
		{
			ID:             "puntos-cupones",
			Category:       "Uso",
			Question:       "¿Cómo funcionan los puntos y los cupones?",
			Answer:         "Los puntos y reconocimientos dependen del programa que configure cada organización. Los cupones se generan en la plataforma, se validan en el comercio y no contienen datos personales en el código QR.",
			Visible:        true,
			SchemaEligible: true,
			Source:         "constitución V",
		},
	}
}
