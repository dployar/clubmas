package site

import "strings"

// HomeTitle y HomeDescription son los valores objetivo del homepage: 57 y 146
// caracteres. Permanecen como borrador hasta que el propietario apruebe el CSV
// de metadatos.
const (
	HomeTitle       = "Nonify: beneficios y fidelización para equipos y clientes"
	HomeDescription = "Nonify conecta a empresas, colaboradores y comercios aliados con beneficios, cupones digitales y fidelización en Paraguay, en una sola plataforma."
)

// PageMeta describe los metadatos de una ruta pública.
type PageMeta struct {
	Path               string
	Title              string
	TitleTemplate      string
	Description        string
	Type               string
	Robots             string
	Approved           bool
	Sitemap            bool
	ApprovalKey        string
	EditorialException bool
}

var publicPages = []PageMeta{
	{Path: "/", Title: HomeTitle, Description: HomeDescription, Type: "website", Robots: "index, follow", Approved: true, Sitemap: true},
	{Path: "/empresas", Title: "Nonify para empresas: beneficios corporativos", Description: "Programas de beneficios, bienestar y fidelización para empresas, cooperativas y organizaciones en Paraguay.", Type: "website", Robots: "index, follow", Approved: true, Sitemap: true, ApprovalKey: "commercial"},
	{Path: "/comercios", Title: "Nonify para comercios: sumá beneficios", Description: "Ofrecé beneficios a comunidades de colaboradores y fidelizá clientes con Nonify. Afiliación de comercios en Paraguay.", Type: "website", Robots: "index, follow", Approved: true, Sitemap: true, ApprovalKey: "commercial"},
	{Path: "/colaboradores", Title: "Nonify para colaboradores: tus beneficios", Description: "Descubrí cómo acceder a tus beneficios, cupones y puntos de Nonify desde cualquier dispositivo en Paraguay.", Type: "website", Robots: "index, follow", Approved: true, Sitemap: true, ApprovalKey: "commercial"},
	{Path: "/precios", Title: "Precios y planes de beneficios corporativos | Nonify", TitleTemplate: "%s", Description: "Conocé los precios de Nonify. Beneficios corporativos desde Gs. 150.000 + IVA al mes, con 30 días de prueba gratuita en Paraguay.", Type: "website", Robots: "noindex, nofollow", Approved: false, Sitemap: true, ApprovalKey: "pricing", EditorialException: true},
	{Path: "/preguntas-frecuentes", Title: "Preguntas frecuentes sobre Nonify", Description: "Respuestas sobre funcionamiento, precios, prueba gratuita, afiliación de comercios, puntos y acceso a Nonify.", Type: "website", Robots: "index, follow", Approved: true, Sitemap: true},
	{Path: "/privacidad", Title: "Política de privacidad de Nonify", Description: "Cómo Nonify recopila, usa y protege los datos personales de empresas, colaboradores y comercios.", Type: "website", Robots: "index, follow", Approved: true, Sitemap: true, ApprovalKey: "privacy"},
	{Path: "/terminos", Title: "Términos y condiciones de Nonify", Description: "Condiciones de uso de la plataforma de beneficios corporativos, cupones y fidelización de Nonify.", Type: "website", Robots: "index, follow", Approved: true, Sitemap: true, ApprovalKey: "terms"},
	{Path: "/recursos", Title: "Recursos sobre beneficios corporativos", Description: "Guías y artículos sobre beneficios para equipos, fidelización de clientes y bienestar organizacional en Paraguay.", Type: "website", Robots: "index, follow", Approved: true, Sitemap: true, ApprovalKey: "resources"},
}

// Page devuelve los metadatos registrados para una ruta.
func Page(path string) (PageMeta, bool) {
	path = normalizePath(path)
	for _, page := range publicPages {
		if page.Path == path {
			return page, true
		}
	}

	return PageMeta{}, false
}

// PublicPages devuelve todas las páginas públicas registradas.
func PublicPages() []PageMeta {
	pages := make([]PageMeta, len(publicPages))
	copy(pages, publicPages)

	return pages
}

func normalizePath(path string) string {
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		return "/" + path
	}

	return path
}
