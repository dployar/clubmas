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

// loadIndexed carga un índice JSON embebido, valida slug/archivo y adjunta el
// cuerpo de cada entrada. Compartido por documentos legales y artículos.
func loadIndexed[T any](
	indexPath string,
	dir string,
	unpack func([]byte) ([]T, error),
	slugOf func(T) string,
	fileOf func(T) string,
	setBody func(*T, []byte),
) ([]T, error) {
	raw, err := fs.ReadFile(resources.Content, indexPath)
	if err != nil {
		return nil, err
	}

	items, err := unpack(raw)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(items))
	result := make([]T, 0, len(items))
	for _, item := range items {
		slug, file := slugOf(item), fileOf(item)
		if err := validateContentMeta(slug, file); err != nil {
			return nil, err
		}
		if seen[slug] {
			return nil, errDuplicateSlug(slug)
		}
		seen[slug] = true

		body, err := fs.ReadFile(resources.Content, path.Join(dir, file))
		if err != nil {
			return nil, err
		}
		setBody(&item, body)
		result = append(result, item)
	}

	return result, nil
}

// LegalDocuments carga y valida todos los textos legales embebidos.
func LegalDocuments() ([]LegalDocument, error) {
	return loadIndexed(
		"legal/index.json",
		"legal",
		func(raw []byte) ([]LegalDocument, error) {
			var index legalIndex
			if err := json.Unmarshal(raw, &index); err != nil {
				return nil, err
			}
			return index.Documents, nil
		},
		func(document LegalDocument) string { return document.Slug },
		func(document LegalDocument) string { return document.File },
		func(document *LegalDocument, body []byte) { document.Body = template.HTML(body) },
	)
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
	return loadIndexed(
		"recursos/index.json",
		"recursos",
		func(raw []byte) ([]ResourceArticle, error) {
			var index resourceIndex
			if err := json.Unmarshal(raw, &index); err != nil {
				return nil, err
			}
			return index.Articles, nil
		},
		func(article ResourceArticle) string { return article.Slug },
		func(article ResourceArticle) string { return article.File },
		func(article *ResourceArticle, body []byte) { article.Body = template.HTML(body) },
	)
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
