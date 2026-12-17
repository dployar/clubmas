package site

import (
	"encoding/json"
	"html/template"
	"io/fs"
	"path"
	"strings"

	"app/resources"
)

// LegalDocument es un texto legal embebido y su estado de aprobación.
type LegalDocument struct {
	Slug          string `json:"slug"`
	Title         string `json:"title"`
	Version       string `json:"version"`
	Approved      bool   `json:"approved"`
	ApprovedAt    string `json:"approved_at"`
	ApprovedBy    string `json:"approved_by"`
	UpdatedAt     string `json:"updated_at"`
	File          string `json:"file"`
	CorporateInfo bool   `json:"corporate_info"`

	Body template.HTML `json:"-"`
}

// ResourceArticle es un artículo educativo embebido y su estado de aprobación.
type ResourceArticle struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PublishedAt string `json:"published_at"`
	UpdatedAt   string `json:"updated_at"`
	Approved    bool   `json:"approved"`
	File        string `json:"file"`
	RelatedPath string `json:"related_path"`
	CTALabel    string `json:"cta_label"`
	CTAURL      string `json:"cta_url"`

	Body template.HTML `json:"-"`
}

type legalIndex struct {
	Documents []LegalDocument `json:"documents"`
}

type resourceIndex struct {
	Articles []ResourceArticle `json:"articles"`
}

// LegalDocuments carga y valida todos los textos legales embebidos.
func LegalDocuments() ([]LegalDocument, error) {
	raw, err := fs.ReadFile(resources.Content, "legal/index.json")
	if err != nil {
		return nil, err
	}

	var index legalIndex
	if err := json.Unmarshal(raw, &index); err != nil {
		return nil, err
	}

	documents := make([]LegalDocument, 0, len(index.Documents))
	seen := map[string]bool{}
	for _, document := range index.Documents {
		if err := validateContentMeta(document.Slug, document.File); err != nil {
			return nil, err
		}
		if seen[document.Slug] {
			return nil, errDuplicateSlug(document.Slug)
		}
		seen[document.Slug] = true

		body, err := fs.ReadFile(resources.Content, path.Join("legal", document.File))
		if err != nil {
			return nil, err
		}
		document.Body = template.HTML(body)
		documents = append(documents, document)
	}

	return documents, nil
}

// LegalDocumentBySlug devuelve un texto legal por su slug.
func LegalDocumentBySlug(slug string) (LegalDocument, bool, error) {
	documents, err := LegalDocuments()
	if err != nil {
		return LegalDocument{}, false, err
	}
	for _, document := range documents {
		if document.Slug == slug {
			return document, true, nil
		}
	}

	return LegalDocument{}, false, nil
}

// ResourceArticles carga y valida los artículos educativos embebidos.
func ResourceArticles() ([]ResourceArticle, error) {
	raw, err := fs.ReadFile(resources.Content, "recursos/index.json")
	if err != nil {
		return nil, err
	}

	var index resourceIndex
	if err := json.Unmarshal(raw, &index); err != nil {
		return nil, err
	}

	articles := make([]ResourceArticle, 0, len(index.Articles))
	seen := map[string]bool{}
	for _, article := range index.Articles {
		if err := validateContentMeta(article.Slug, article.File); err != nil {
			return nil, err
		}
		if seen[article.Slug] {
			return nil, errDuplicateSlug(article.Slug)
		}
		seen[article.Slug] = true

		body, err := fs.ReadFile(resources.Content, path.Join("recursos", article.File))
		if err != nil {
			return nil, err
		}
		article.Body = template.HTML(body)
		articles = append(articles, article)
	}

	return articles, nil
}

// ResourceBySlug devuelve un artículo aprobado por su slug.
func ResourceBySlug(slug string) (ResourceArticle, bool, error) {
	articles, err := ResourceArticles()
	if err != nil {
		return ResourceArticle{}, false, err
	}
	for _, article := range articles {
		if article.Slug == slug {
			return article, true, nil
		}
	}

	return ResourceArticle{}, false, nil
}

func validateContentMeta(slug, file string) error {
	if slug == "" || strings.ContainsAny(slug, "/\\.") {
		return errInvalidSlug(slug)
	}
	if file == "" || path.IsAbs(file) || strings.Contains(file, "..") {
		return errInvalidFile(file)
	}

	return nil
}

type contentError string

func (e contentError) Error() string { return string(e) }

func errInvalidSlug(slug string) error { return contentError("slug de contenido inválido: " + slug) }
func errInvalidFile(file string) error {
	return contentError("archivo de contenido inválido: " + file)
}
func errDuplicateSlug(slug string) error {
	return contentError("slug de contenido duplicado: " + slug)
}
