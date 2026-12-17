package site

import "slices"

// PageAvailability es la única fuente de verdad para decidir si una ruta
// pública debe servirse, enlazarse o indexarse.
type PageAvailability struct {
	Meta      PageMeta
	Available bool // la ruta responde 200
	Linkable  bool // puede enlazarse desde sitemap/llms/navegación sin dar 404
	Indexable bool // puede incluirse en sitemap y anunciarse como indexable
}

// ResolvePages evalúa todas las páginas públicas con las aprobaciones legales
// indicadas. Un documento legal requiere approved en archivo y estar publicado.
func ResolvePages(settings Landing, legalApproved map[string]bool) []PageAvailability {
	pages := PublicPages()
	result := make([]PageAvailability, 0, len(pages))
	for _, meta := range pages {
		availability := PageAvailability{Meta: meta}

		switch meta.ApprovalKey {
		case "":
			availability.Available = meta.Approved || meta.EditorialException
		case "pricing":
			// Excepción editorial: responde 200 con noindex hasta aprobarse.
			availability.Available = true
		case "privacy", "terms":
			slug := meta.Path[1:]
			availability.Available = settings.IsPublished(meta.ApprovalKey) && legalApproved[slug]
		default:
			availability.Available = meta.Approved && settings.IsPublished(meta.ApprovalKey)
		}

		if meta.EditorialException {
			availability.Linkable = availability.Available
			availability.Indexable = availability.Available && meta.Approved && settings.IsPublished(meta.ApprovalKey)
		} else {
			availability.Linkable = availability.Available && meta.Approved
			availability.Indexable = availability.Linkable
		}

		result = append(result, availability)
	}

	return result
}

// EffectivePages resuelve las páginas usando los documentos legales embebidos.
func EffectivePages(settings Landing) ([]PageAvailability, error) {
	approved := map[string]bool{}
	documents, err := LegalDocuments()
	if err != nil {
		return nil, err
	}
	for _, document := range documents {
		if document.Approved {
			approved[document.Slug] = true
		}
	}

	return ResolvePages(settings, approved), nil
}

// PageStatus devuelve el estado efectivo de una ruta pública.
func PageStatus(settings Landing, path string) (PageAvailability, bool, error) {
	pages, err := EffectivePages(settings)
	if err != nil {
		return PageAvailability{}, false, err
	}
	for _, page := range pages {
		if page.Meta.Path == normalizePath(path) {
			return page, true, nil
		}
	}

	return PageAvailability{}, false, nil
}

// SitemapPages devuelve las entradas indexables que deben publicarse.
func SitemapPages(settings Landing) ([]PageMeta, error) {
	pages, err := EffectivePages(settings)
	if err != nil {
		return nil, err
	}
	entries := make([]PageMeta, 0, len(pages))
	for _, page := range pages {
		if page.Indexable && page.Meta.Sitemap {
			entries = append(entries, page.Meta)
		}
	}

	return entries, nil
}

// LinkablePages devuelve las páginas que pueden enlazarse sin conducir a 404.
func LinkablePages(settings Landing) ([]PageMeta, error) {
	pages, err := EffectivePages(settings)
	if err != nil {
		return nil, err
	}
	entries := make([]PageMeta, 0, len(pages))
	for _, page := range pages {
		if page.Linkable {
			entries = append(entries, page.Meta)
		}
	}

	return entries, nil
}

// attachLinkablePaths precarga las rutas enlazables para las plantillas.
func attachLinkablePaths(settings *Landing) error {
	entries, err := LinkablePages(*settings)
	if err != nil {
		return err
	}
	settings.LinkablePaths = make([]string, 0, len(entries))
	for _, entry := range entries {
		settings.LinkablePaths = append(settings.LinkablePaths, entry.Path)
	}

	return nil
}

// IsLinkable indica si una ruta pública puede enlazarse sin dar 404.
func (l Landing) IsLinkable(path string) bool {
	return slices.Contains(l.LinkablePaths, normalizePath(path))
}
