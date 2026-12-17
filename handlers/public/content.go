package public

import (
	"go.laravel.com/head"
	"go.laravel.com/web"

	"app/services/site"
)

// Privacy publica la política de privacidad aprobada.
func Privacy(r *web.Request) *web.Response { return legalPage(r, "privacidad") }

// Terms publica los términos y condiciones aprobados.
func Terms(r *web.Request) *web.Response { return legalPage(r, "terminos") }

func legalPage(r *web.Request, slug string) *web.Response {
	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}
	if !settings.IsPublished(slug) {
		return web.Abort(404)
	}

	document, ok, err := site.LegalDocumentBySlug(slug)
	if err != nil {
		return web.Fail(err)
	}
	if !ok || !document.Approved {
		return web.Abort(404)
	}

	applyHead(r, "/"+slug, settings)

	return web.View("public.page", struct {
		Document site.LegalDocument
		Settings site.Landing
	}{document, settings})
}

// FAQ publica las preguntas frecuentes y su FAQPage JSON-LD.
func FAQ(r *web.Request) *web.Response {
	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}

	entries := site.FAQ()
	applyHead(r, "/preguntas-frecuentes", settings)
	head.Merge(r, head.Head{Schemas: []head.Schema{site.FAQSchema(entries)}})

	return web.View("public.faq", struct {
		Entries  []site.FAQEntry
		Settings site.Landing
	}{entries, settings})
}

// Empresas publica la página comercial para organizaciones.
func Empresas(r *web.Request) *web.Response {
	return commercialPage(r, "/empresas", "public.empresas")
}

// Comercios publica la página comercial para comercios aliados.
func Comercios(r *web.Request) *web.Response {
	return commercialPage(r, "/comercios", "public.comercios")
}

// Colaboradores publica la página comercial para beneficiarios.
func Colaboradores(r *web.Request) *web.Response {
	return commercialPage(r, "/colaboradores", "public.colaboradores")
}

func commercialPage(r *web.Request, path, view string) *web.Response {
	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}
	if !settings.IsPublished("commercial") {
		return web.Abort(404)
	}

	applyHead(r, path, settings)

	return web.View(view, struct {
		Settings site.Landing
	}{settings})
}
