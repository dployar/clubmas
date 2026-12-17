package unit_test

import (
	"testing"

	"app/services/site"
)

func TestHomeMetadataMatchesTargetLengths(t *testing.T) {
	if got, want := len([]rune(site.HomeTitle)), 57; got != want {
		t.Errorf("HomeTitle tiene %d caracteres, se esperaban %d", got, want)
	}
	if got, want := len([]rune(site.HomeDescription)), 146; got != want {
		t.Errorf("HomeDescription tiene %d caracteres, se esperaban %d", got, want)
	}
}

func TestPublicMetadataIsUnique(t *testing.T) {
	titles := map[string]bool{}
	descriptions := map[string]bool{}

	for _, page := range site.PublicPages() {
		if page.Title == "" || page.Description == "" {
			t.Errorf("%s no tiene title o description", page.Path)
		}
		if titles[page.Title] {
			t.Errorf("title duplicado: %q", page.Title)
		}
		if descriptions[page.Description] {
			t.Errorf("description duplicada: %q", page.Description)
		}
		titles[page.Title] = true
		descriptions[page.Description] = true
	}
}

func TestFAQSchemaMatchesVisibleEntries(t *testing.T) {
	entries := site.FAQ()
	visible := 0
	for _, entry := range entries {
		if entry.Visible && entry.SchemaEligible {
			visible++
		}
	}

	if got := len(site.FAQSchema(entries)); got != visible {
		t.Errorf("FAQPage tiene %d preguntas, se esperaban %d visibles", got, visible)
	}
}

func TestOrganizationOmitsEmptySameAs(t *testing.T) {
	organization := site.OrganizationSchema(nil)
	if _, exists := organization["sameAs"]; exists {
		t.Errorf("sameAs debe omitirse sin perfiles verificados, se obtuvo %v", organization["sameAs"])
	}
	if organization["description"] == "" {
		t.Error("Organization debe incluir descripción factual")
	}

	organization = site.OrganizationSchema([]string{"https://example.com/perfil"})
	profiles, _ := organization["sameAs"].([]string)
	if len(profiles) != 1 {
		t.Errorf("sameAs debe incluir el perfil verificado, se obtuvo %v", organization["sameAs"])
	}
}

func TestEmbeddedContentLoads(t *testing.T) {
	legal, err := site.LegalDocuments()
	if err != nil {
		t.Fatalf("LegalDocuments() error = %v", err)
	}
	if len(legal) < 2 {
		t.Errorf("se esperaban al menos 2 documentos legales, se obtuvieron %d", len(legal))
	}

	articles, err := site.ResourceArticles()
	if err != nil {
		t.Fatalf("ResourceArticles() error = %v", err)
	}
	if len(articles) < 3 {
		t.Errorf("se esperaban al menos 3 artículos, se obtuvieron %d", len(articles))
	}

	for _, article := range articles {
		if article.RelatedPath == "" || article.CTALabel == "" {
			t.Errorf("el artículo %s no tiene enlace comercial o CTA", article.Slug)
		}
	}
}
