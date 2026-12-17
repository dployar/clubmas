package public

import (
	"fmt"
	"strconv"

	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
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
	status, found, err := site.PageStatus(settings, "/"+slug)
	if err != nil {
		return web.Fail(err)
	}
	if !found || !status.Available {
		return web.Abort(404)
	}

	document, ok, err := site.LegalDocumentBySlug(slug)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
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
	status, found, err := site.PageStatus(settings, path)
	if err != nil {
		return web.Fail(err)
	}
	if !found || !status.Available {
		return web.Abort(404)
	}

	applyHead(r, path, settings)

	return web.View(view, struct {
		Settings site.Landing
	}{settings})
}

// Precios publica la página de precios y la calculadora comercial.
func Precios(r *web.Request) *web.Response {
	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}

	applyHead(r, "/precios", settings)

	pricing := site.CommercialPricing()
	status, found, err := site.PageStatus(settings, "/precios")
	if err != nil {
		return web.Fail(err)
	}
	indexable := found && status.Indexable
	if indexable {
		head.Merge(r, head.Head{Robots: "index, follow"})
	}

	head.Merge(r, head.Head{Schemas: []head.Schema{
		jsonld.Thing{
			"@type":               "SoftwareApplication",
			"name":                site.BrandName,
			"applicationCategory": "BusinessApplication",
			"operatingSystem":     "Web",
			"url":                 baseURL(r) + "/precios",
			"offers": jsonld.Thing{
				"@type":         "Offer",
				"price":         strconv.FormatInt(pricing.MinimumMonthly, 10),
				"priceCurrency": "PYG",
				"url":           baseURL(r) + "/precios",
				"description":   fmt.Sprintf("Mínimo mensual con hasta %d colaboradores habilitados; Gs. %s más IVA por colaborador adicional", pricing.IncludedCollaborators, pricing.ExtraLabel()),
				"priceSpecification": jsonld.Thing{
					"@type":                 "UnitPriceSpecification",
					"price":                 strconv.FormatInt(pricing.MinimumMonthly, 10),
					"priceCurrency":         "PYG",
					"billingDuration":       "P1M",
					"billingIncrement":      1,
					"unitCode":              "MON",
					"valueAddedTaxIncluded": false,
				},
			},
		},
	}})

	return web.View("public.precios", struct {
		Settings  site.Landing
		Pricing   site.Pricing
		Indexable bool
	}{settings, pricing, indexable})
}
