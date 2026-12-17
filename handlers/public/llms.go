package public

import (
	"strings"

	"go.laravel.com/web"

	"app/services/site"
)

// LlmsTxt publica información factual y enlaces oficiales para asistentes de IA.
func LlmsTxt(r *web.Request) *web.Response {
	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}

	base := baseURL(r)
	var body strings.Builder
	body.WriteString("# Nonify\n\n")
	body.WriteString("> Nonify es una plataforma paraguaya de beneficios corporativos, fidelización y bienestar organizacional que conecta organizaciones, colaboradores y comercios aliados.\n\n")

	body.WriteString("## Producto\n")
	body.WriteString("- Desarrollado por Dployar (https://dployar.com).\n")
	body.WriteString("- Mercado: Paraguay. Idioma: español. Moneda: guaraní (PYG).\n")
	body.WriteString("- Beneficios para empresas, cooperativas, asociaciones y organizaciones; fidelización de clientes; afiliación de comercios aliados.\n\n")

	body.WriteString("## Páginas oficiales\n")
	for _, page := range site.PublicPages() {
		if page.ApprovalKey != "" && !settings.IsPublished(page.ApprovalKey) {
			continue
		}
		body.WriteString("- [" + page.Title + "](" + base + page.Path + ")\n")
	}
	body.WriteString("- [Dployar](" + site.DeveloperURL + "/proyectos/nonify)\n\n")

	body.WriteString("## Preguntas frecuentes\n")
	for _, entry := range site.FAQ() {
		if !entry.Visible {
			continue
		}
		body.WriteString("- " + entry.Question + " " + entry.Answer + "\n")
	}

	body.WriteString("\n## Contacto\n")
	body.WriteString("- Sitio oficial: " + base + "/\n")
	if settings.ContactEmail != "" {
		body.WriteString("- Correo: " + settings.ContactEmail + "\n")
	}

	response := web.Text(body.String())
	response.Header.Set("Content-Type", "text/plain; charset=utf-8")
	response.Header.Set("Cache-Control", "public, max-age=3600")

	return response
}
