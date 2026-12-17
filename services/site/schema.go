package site

import (
	"strings"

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

// OrganizationSchema describe a Nonify. sameAs solo incluye perfiles verificados.
func OrganizationSchema(sameAs []string) jsonld.Organization {
	organization := jsonld.Organization{
		Name: BrandName,
		URL:  OfficialURL,
		Logo: OfficialURL + "/favicon.svg",
	}
	if len(sameAs) > 0 {
		organization.SameAs = sameAs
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
		"description":         "Plataforma de beneficios corporativos, cupones digitales y fidelización para empresas, colaboradores y comercios aliados.",
		"publisher": map[string]any{
			"@type": "Organization",
			"name":  DeveloperName,
			"url":   DeveloperURL,
		},
	}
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
