package site

import (
	"strings"

	"fmt"
	"strconv"

	"go.laravel.com/head/jsonld"
)

const (
	// BrandName es el nombre público del producto.
	BrandName = "Nonify"
	// OfficialURL es el sitio oficial usado en las entidades digitales.
	OfficialURL = "https://nonify.app"
	// DeveloperName y DeveloperURL identifican a la empresa desarrolladora.
	DeveloperName = "Dployar"
	DeveloperURL  = "https://dployar.com"
)

// BaseURL normaliza la raíz de la petición para construir URLs absolutas.
func BaseURL(root string) string {
	root = strings.TrimRight(strings.TrimSpace(root), "/")
	if root == "" {
		return OfficialURL
	}

	return root
}

// OrganizationSchema describe a Nonify con descripción factual. sameAs solo
// incluye perfiles verificados y se omite cuando no hay ninguno.
func OrganizationSchema(sameAs []string) jsonld.Thing {
	organization := jsonld.Thing{
		"@type":       "Organization",
		"name":        BrandName,
		"url":         OfficialURL,
		"logo":        OfficialURL + "/favicon.svg",
		"description": "Plataforma paraguaya de beneficios corporativos, cupones digitales y fidelización para empresas, colaboradores y comercios aliados.",
	}
	if len(sameAs) > 0 {
		organization["sameAs"] = sameAs
	}

	return organization
}

// WebSiteSchema describe el sitio oficial y su idioma.
func WebSiteSchema(base string) jsonld.Thing {
	return jsonld.Thing{
		"@type":      "WebSite",
		"name":       BrandName,
		"url":        BaseURL(base) + "/",
		"inLanguage": "es-PY",
		"publisher": map[string]any{
			"@type": "Organization",
			"name":  BrandName,
			"url":   OfficialURL,
		},
	}
}

// WebPageSchema describe una página concreta.
func WebPageSchema(name, description, url string) jsonld.WebPage {
	return jsonld.WebPage{Name: name, Description: description, URL: url}
}

// SoftwareApplicationSchema describe el producto y su relación con Dployar.
func SoftwareApplicationSchema(base string) jsonld.Thing {
	return jsonld.Thing{
		"@type":               "SoftwareApplication",
		"name":                BrandName,
		"applicationCategory": "BusinessApplication",
		"operatingSystem":     "Web",
		"url":                 BaseURL(base) + "/",
		"logo":                OfficialURL + "/favicon.svg",
		"description":         "Plataforma de beneficios corporativos, cupones digitales y fidelización para empresas, colaboradores y comercios aliados.",
		"publisher": map[string]any{
			"@type": "Organization",
			"name":  DeveloperName,
			"url":   DeveloperURL,
		},
	}
}

// PricingSoftwareApplicationSchema construye el producto con la oferta real en
// guaraníes, periodicidad mensual e IVA no incluido.
func PricingSoftwareApplicationSchema(base string, pricing Pricing) jsonld.Thing {
	pageURL := BaseURL(base) + "/precios"
	schema := SoftwareApplicationSchema(base)
	schema["url"] = pageURL
	schema["offers"] = jsonld.Thing{
		"@type":         "Offer",
		"price":         strconv.FormatInt(pricing.MinimumMonthly, 10),
		"priceCurrency": "PYG",
		"url":           pageURL,
		"description": fmt.Sprintf("Mínimo mensual con hasta %d colaboradores habilitados; Gs. %s más IVA por colaborador adicional",
			pricing.IncludedCollaborators, pricing.ExtraLabel()),
		"priceSpecification": jsonld.Thing{
			"@type":                 "UnitPriceSpecification",
			"price":                 strconv.FormatInt(pricing.MinimumMonthly, 10),
			"priceCurrency":         "PYG",
			"billingDuration":       "P1M",
			"billingIncrement":      1,
			"unitCode":              "MON",
			"valueAddedTaxIncluded": false,
		},
	}

	return schema
}

// FAQSchema construye FAQPage solo con las entradas visibles y elegibles.
func FAQSchema(entries []FAQEntry) jsonld.FAQ {
	faq := make(jsonld.FAQ, 0, len(entries))
	for _, entry := range entries {
		if !entry.Visible || !entry.SchemaEligible {
			continue
		}
		faq = append(faq, jsonld.Question{Question: entry.Question, Answer: entry.Answer})
	}

	return faq
}
