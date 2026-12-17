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
	linkable, err := site.LinkablePages(settings)
	if err != nil {
		return web.Fail(err)
	}
	for _, page := range linkable {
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

	body.WriteString("\n## Política de IA\n")
	body.WriteString("- Rastreo permitido para motores de búsqueda y agentes que responden consultas iniciadas por usuarios (por ejemplo OAI-SearchBot, ChatGPT-User, PerplexityBot, Claude-SearchBot y Claude-User).\n")
	body.WriteString("- Rastreadores oficialmente destinados al entrenamiento de modelos bloqueados en /robots.txt (GPTBot, ClaudeBot, Google-Extended, Applebot-Extended y CCBot).\n")
	body.WriteString("- Esta política es una declaración de preferencia: no es un control de seguridad ni garantiza la exclusión del entrenamiento.\n")
	body.WriteString("- No se exponen rutas privadas, credenciales ni documentación interna en este archivo.\n")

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
